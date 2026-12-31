package app

// Integration tests for critical workflows. They run against a real PostgreSQL database:
//
//	TEST_DATABASE_URL=postgres://user:pass@localhost:5432/vartique_test?sslmode=disable go test ./...
//
// The database is reset (all tables dropped) at the start of the run. Skipped when the variable is unset.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/config"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/database"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	srv *httptest.Server
	tdb *gorm.DB
)

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		fmt.Println("TEST_DATABASE_URL not set; skipping integration tests")
		os.Exit(0)
	}
	gin.SetMode(gin.TestMode)
	db, err := database.Connect(dsn, false)
	if err != nil {
		panic(err)
	}
	db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`)
	if err := database.Migrate(db); err != nil {
		panic(err)
	}
	if err := database.Seed(context.Background(), db, "../../../database/seeds"); err != nil {
		panic(err)
	}
	cfg := &config.Config{Env: "test", JWTSecret: "integration-test-secret-integration-test", AccessTTL: 600e9, RefreshTTL: 3600e9, UploadDir: os.TempDir()}
	os.Setenv("DEMO_PASSWORD", "TestPass#123")
	if err := SeedDemoUsers(db, cfg); err != nil {
		panic(err)
	}
	tdb = db
	srv = httptest.NewServer(Router(cfg, db))
	code := m.Run()
	srv.Close()
	os.Exit(code)
}

type resp struct {
	Status int
	Body   map[string]any
}

func call(t *testing.T, method, path, token string, body any, headers ...string) resp {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, srv.URL+"/api/v1"+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := resp{Status: res.StatusCode}
	json.NewDecoder(res.Body).Decode(&out.Body)
	return out
}

func data(r resp) map[string]any { d, _ := r.Body["data"].(map[string]any); return d }

func login(t *testing.T, who string) string {
	r := call(t, "POST", "/auth/login", "", map[string]string{"email": who + "@vartiqueworld.test", "password": "TestPass#123"})
	if r.Status != 200 {
		t.Fatalf("login %s: %d %v", who, r.Status, r.Body)
	}
	return data(r)["access_token"].(string)
}

func stock(id int) int {
	var q int
	tdb.Raw(`SELECT quantity FROM inventory WHERE product_id = ?`, id).Scan(&q)
	return q
}

func order(items ...[2]int) map[string]any {
	var it []map[string]int
	for _, i := range items {
		it = append(it, map[string]int{"product_id": i[0], "quantity": i[1]})
	}
	return map[string]any{"items": it, "fulfillment_method": "pickup", "pay_in_store": true, "contact": map[string]string{"name": "Test Buyer", "phone": "5550000000"}}
}

func TestAuthAndRBAC(t *testing.T) {
	cust, mgr := login(t, "customer"), login(t, "manager")
	if r := call(t, "GET", "/users", "", nil); r.Status != 401 {
		t.Fatalf("anonymous /users: want 401, got %d", r.Status)
	}
	if r := call(t, "GET", "/users", cust, nil); r.Status != 403 {
		t.Fatalf("customer /users: want 403, got %d", r.Status)
	}
	if r := call(t, "GET", "/reports/dashboard", cust, nil); r.Status != 403 {
		t.Fatalf("customer dashboard: want 403, got %d", r.Status)
	}
	if r := call(t, "GET", "/settings", mgr, nil); r.Status != 403 {
		t.Fatalf("manager settings: want 403, got %d", r.Status)
	}
	if r := call(t, "PUT", "/products/90", mgr, map[string]any{"selling_price": 1}); r.Status != 403 {
		t.Fatalf("manager price change: want 403, got %d", r.Status)
	}
	if r := call(t, "GET", "/me", mgr, nil); r.Status != 403 {
		t.Fatalf("manager /me: want 403, got %d", r.Status)
	}
	if r := call(t, "GET", "/users", "Bearer.garbage.token", nil); r.Status != 401 {
		t.Fatalf("bad token: want 401, got %d", r.Status)
	}
	// Admin grants managers price permission; it takes effect immediately.
	admin := login(t, "admin")
	var roleID int64
	tdb.Raw(`SELECT id FROM roles WHERE name = 'MANAGER'`).Scan(&roleID)
	var codes []string
	tdb.Raw(`SELECT p.code FROM permissions p JOIN role_permissions rp ON rp.permission_id = p.id WHERE rp.role_id = ?`, roleID).Scan(&codes)
	if r := call(t, "PUT", fmt.Sprintf("/roles/%d/permissions", roleID), admin, map[string]any{"permissions": append(codes, "products.price")}); r.Status != 200 {
		t.Fatalf("grant: %d %v", r.Status, r.Body)
	}
	if r := call(t, "PUT", "/products/90", mgr, map[string]any{"selling_price": 44.99}); r.Status != 200 {
		t.Fatalf("manager price change after grant: want 200, got %d %v", r.Status, r.Body)
	}
	if r := call(t, "PUT", fmt.Sprintf("/roles/%d/permissions", roleID), admin, map[string]any{"permissions": append(codes, "users.manage")}); r.Status != 400 {
		t.Fatalf("granting users.manage to managers must be refused, got %d", r.Status)
	}
	call(t, "PUT", fmt.Sprintf("/roles/%d/permissions", roleID), admin, map[string]any{"permissions": codes})
}

func TestRefreshTokenRotation(t *testing.T) {
	r := call(t, "POST", "/auth/login", "", map[string]string{"email": "customer@vartiqueworld.test", "password": "TestPass#123"})
	rt := data(r)["refresh_token"].(string)
	r2 := call(t, "POST", "/auth/refresh", "", map[string]string{"refresh_token": rt})
	if r2.Status != 200 {
		t.Fatalf("refresh: %d", r2.Status)
	}
	if r3 := call(t, "POST", "/auth/refresh", "", map[string]string{"refresh_token": rt}); r3.Status != 401 {
		t.Fatalf("reusing a rotated refresh token must fail, got %d", r3.Status)
	}
	if r4 := call(t, "POST", "/auth/refresh", "", map[string]string{"refresh_token": data(r2)["refresh_token"].(string)}); r4.Status != 401 {
		t.Fatalf("token reuse must revoke the whole session family, got %d", r4.Status)
	}
}

func TestCheckoutPricingStockAndIdempotency(t *testing.T) {
	before := stock(77)
	body := order([2]int{77, 6}, [2]int{2, 2}, [2]int{3, 1}) // 6 magnets (1 free) + 3 value perfumes (3 for $24)
	r := call(t, "POST", "/checkout", "", body, "Idempotency-Key", "itest-key-1")
	if r.Status != 201 {
		t.Fatalf("checkout: %d %v", r.Status, r.Body)
	}
	o := data(r)["order"].(map[string]any)
	if o["subtotal"].(float64) != 58.95 || o["tax_total"].(float64) != 3.54 || o["grand_total"].(float64) != 62.49 {
		t.Fatalf("totals wrong: %v %v %v", o["subtotal"], o["tax_total"], o["grand_total"])
	}
	if stock(77) != before-6 {
		t.Fatalf("stock not deducted: %d -> %d", before, stock(77))
	}
	again := call(t, "POST", "/checkout", "", body, "Idempotency-Key", "itest-key-1")
	if again.Status != 200 || data(again)["reused"] != true || stock(77) != before-6 {
		t.Fatalf("duplicate submission must return the same order without touching stock: %d %v", again.Status, again.Body)
	}
}

func TestNoOverselling(t *testing.T) {
	tdb.Exec(`UPDATE inventory SET quantity = 5 WHERE product_id = 95`)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, conflict := 0, 0
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := call(t, "POST", "/checkout", "", order([2]int{95, 1}), "X-Forwarded-For", fmt.Sprintf("10.0.0.%d", i))
			mu.Lock()
			defer mu.Unlock()
			switch r.Status {
			case 201:
				ok++
			case 409:
				conflict++
			}
		}(i)
	}
	wg.Wait()
	if ok != 5 || stock(95) != 0 {
		t.Fatalf("expected exactly 5 successful orders and 0 stock, got ok=%d conflict=%d stock=%d", ok, conflict, stock(95))
	}
}

func TestCancelRestocksAndRefund(t *testing.T) {
	admin := login(t, "admin")
	before := stock(100)
	r := call(t, "POST", "/checkout", "", order([2]int{100, 2}))
	id := int(data(r)["order"].(map[string]any)["id"].(float64))
	if c := call(t, "POST", fmt.Sprintf("/orders/%d/cancel", id), admin, map[string]string{"reason": "customer asked"}); c.Status != 200 {
		t.Fatalf("cancel: %d %v", c.Status, c.Body)
	}
	if stock(100) != before {
		t.Fatalf("cancel must restock: want %d got %d", before, stock(100))
	}
	// Paid order: partial refund then full refund with restock.
	r = call(t, "POST", "/checkout", "", order([2]int{100, 1}))
	o := data(r)["order"].(map[string]any)
	id, num := int(o["id"].(float64)), o["order_number"].(string)
	if p := call(t, "POST", fmt.Sprintf("/orders/%d/mark-paid", id), admin, map[string]string{"method": "card"}); p.Status != 200 {
		t.Fatalf("mark paid %s: %d %v", num, p.Status, p.Body)
	}
	if p := call(t, "POST", fmt.Sprintf("/orders/%d/refund", id), admin, map[string]any{"reason": "scratched box", "amount": 5}); p.Status != 201 {
		t.Fatalf("partial refund: %d %v", p.Status, p.Body)
	}
	if p := call(t, "POST", fmt.Sprintf("/orders/%d/refund", id), admin, map[string]any{"reason": "too much", "amount": 1000}); p.Status != 422 {
		t.Fatalf("over-refund must be refused, got %d", p.Status)
	}
	if p := call(t, "POST", fmt.Sprintf("/orders/%d/refund", id), admin, map[string]any{"reason": "returned", "restock": true}); p.Status != 201 {
		t.Fatalf("full refund: %d %v", p.Status, p.Body)
	}
	var status string
	tdb.Raw(`SELECT payment_status FROM orders WHERE id = ?`, id).Scan(&status)
	if status != "refunded" || stock(100) != before {
		t.Fatalf("after full refund: status=%s stock=%d want refunded/%d", status, stock(100), before)
	}
	var audits int64
	tdb.Raw(`SELECT count(*) FROM audit_logs WHERE action = 'order.refunded' AND entity_id = ?`, id).Scan(&audits)
	if audits != 2 {
		t.Fatalf("refunds must be audit logged, got %d entries", audits)
	}
}

func TestDeliveryMinimum(t *testing.T) {
	b := order([2]int{77, 1})
	b["fulfillment_method"] = "delivery"
	b["address"] = map[string]string{"line1": "1 Main St", "city": "Springfield", "state": "VA", "postal_code": "22150"}
	if r := call(t, "POST", "/checkout", "", b); r.Status != 422 {
		t.Fatalf("delivery under $50 must be refused, got %d", r.Status)
	}
}
