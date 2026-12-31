// Package reports provides dashboards, sales/financial reports, CSV/Excel exports, expenses and audit logs.
package reports

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/middleware"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/settings"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type Handler struct{ DB *gorm.DB }

const tz = "America/New_York"

func (h *Handler) Register(rg *gin.RouterGroup) {
	fin := middleware.RequirePerm("reports.financial")
	rg.GET("/reports/dashboard", middleware.RequirePerm("dashboard.view"), h.dashboard)
	rg.GET("/reports/sales", middleware.RequirePerm("reports.view"), h.sales)
	rg.GET("/reports/best-sellers", middleware.RequirePerm("reports.view"), h.bestSellers)
	rg.GET("/reports/categories", middleware.RequirePerm("reports.view"), h.byCategory)
	rg.GET("/reports/financial", fin, h.financial)
	rg.GET("/reports/products", fin, h.productProfit)
	rg.GET("/reports/tax", fin, h.tax)
	rg.GET("/reports/export", middleware.RequirePerm("reports.view"), h.export)
	rg.GET("/expenses", middleware.RequirePerm("expenses.manage", "reports.financial"), h.expenses)
	rg.POST("/expenses", middleware.RequirePerm("expenses.manage"), h.addExpense)
	rg.DELETE("/expenses/:id", middleware.RequirePerm("expenses.manage"), h.deleteExpense)
	rg.GET("/audit-logs", middleware.RequirePerm("audit.view"), h.auditLogs)
}

// period parses ?from&to (YYYY-MM-DD, store time zone). Default: last 30 days.
func period(c *gin.Context) (string, string) {
	loc, _ := time.LoadLocation(tz)
	now := time.Now().In(loc)
	from, to := c.Query("from"), c.Query("to")
	if _, err := time.Parse("2006-01-02", to); err != nil {
		to = now.Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", from); err != nil {
		from = now.AddDate(0, 0, -29).Format("2006-01-02")
	}
	return from, to
}

const saleDay = "(s.sold_at AT TIME ZONE '" + tz + "')::date"

type totals struct {
	Orders      int64   `json:"orders"`
	Revenue     float64 `json:"revenue"`
	Tax         float64 `json:"tax"`
	Gross       float64 `json:"gross_sales"`
	Cost        float64 `json:"cost,omitempty"`
	GrossProfit float64 `json:"gross_profit,omitempty"`
	Margin      float64 `json:"margin_percent,omitempty"`
	Refunds     float64 `json:"refunds"`
	AvgOrder    float64 `json:"average_order"`
}

func (h *Handler) totals(from, to string, fin bool) totals {
	var t totals
	h.DB.Raw(`SELECT COUNT(*) AS orders, COALESCE(SUM(subtotal),0) AS revenue, COALESCE(SUM(tax_total),0) AS tax, COALESCE(SUM(grand_total),0) AS gross,
	  COALESCE(SUM(cost_total),0) AS cost, COALESCE(SUM(gross_profit),0) AS gross_profit FROM sales s WHERE `+saleDay+` BETWEEN ? AND ?`, from, to).Scan(&t)
	h.DB.Raw(`SELECT COALESCE(SUM(amount),0) FROM refunds WHERE status = 'completed' AND (created_at AT TIME ZONE '`+tz+`')::date BETWEEN ? AND ?`, from, to).Scan(&t.Refunds)
	if t.Orders > 0 {
		t.AvgOrder = httpx.R2(t.Revenue / float64(t.Orders))
	}
	if t.Revenue > 0 {
		t.Margin = httpx.R2(t.GrossProfit / t.Revenue * 100)
	}
	if !fin {
		t.Cost, t.GrossProfit, t.Margin = 0, 0, 0
	}
	return t
}

type point struct {
	Period      string  `json:"period"`
	Orders      int64   `json:"orders"`
	Revenue     float64 `json:"revenue"`
	GrossProfit float64 `json:"gross_profit,omitempty"`
}

func (h *Handler) series(from, to, group string, fin bool) []point {
	trunc := map[string]string{"day": "day", "week": "week", "month": "month", "year": "year"}[group]
	if trunc == "" {
		trunc = "day"
	}
	out := []point{}
	h.DB.Raw(`SELECT to_char(date_trunc('`+trunc+`', s.sold_at AT TIME ZONE '`+tz+`'), 'YYYY-MM-DD') AS period, COUNT(*) AS orders,
	  COALESCE(SUM(subtotal),0) AS revenue, COALESCE(SUM(gross_profit),0) AS gross_profit
	  FROM sales s WHERE `+saleDay+` BETWEEN ? AND ? GROUP BY 1 ORDER BY 1`, from, to).Scan(&out)
	if !fin {
		for i := range out {
			out[i].GrossProfit = 0
		}
	}
	return out
}

type seller struct {
	ProductID int64   `json:"product_id"`
	Name      string  `json:"name"`
	SKU       string  `json:"sku"`
	Units     int64   `json:"units"`
	Revenue   float64 `json:"revenue"`
	Cost      float64 `json:"cost,omitempty"`
	Profit    float64 `json:"profit,omitempty"`
	Margin    float64 `json:"margin_percent,omitempty"`
}

func (h *Handler) sellers(from, to string, limit int, orderBy string) []seller {
	out := []seller{}
	h.DB.Raw(`SELECT oi.product_id, MAX(oi.name) AS name, MAX(oi.sku) AS sku, SUM(oi.quantity) AS units, SUM(oi.line_total) AS revenue,
	  SUM(oi.unit_cost * oi.quantity) AS cost, SUM(oi.line_total - oi.unit_cost * oi.quantity) AS profit,
	  CASE WHEN SUM(oi.line_total) > 0 THEN ROUND(SUM(oi.line_total - oi.unit_cost * oi.quantity) / SUM(oi.line_total) * 100, 2) ELSE 0 END AS margin
	  FROM order_items oi JOIN sales s ON s.order_id = oi.order_id WHERE `+saleDay+` BETWEEN ? AND ?
	  GROUP BY oi.product_id ORDER BY `+orderBy+` DESC LIMIT ?`, from, to, limit).Scan(&out)
	return out
}

func (h *Handler) dashboard(c *gin.Context) {
	fin := middleware.Current(c).Can("reports.financial")
	loc, _ := time.LoadLocation(tz)
	today := time.Now().In(loc).Format("2006-01-02")
	monthStart := time.Now().In(loc).Format("2006-01") + "-01"
	yearStart := time.Now().In(loc).Format("2006") + "-01-01"
	from, to := period(c)
	out := gin.H{
		"today": h.totals(today, today, fin), "month": h.totals(monthStart, today, fin), "year": h.totals(yearStart, today, fin), "period": h.totals(from, to, fin),
		"from": from, "to": to,
		"daily_trend":   h.series(from, to, "day", fin),
		"monthly_trend": h.series(time.Now().In(loc).AddDate(-1, 0, 0).Format("2006-01")+"-01", today, "month", fin),
		"best_sellers":  h.sellers(from, to, 5, "units"),
	}
	var counts struct {
		Customers     int64 `json:"customers"`
		Products      int64 `json:"products"`
		OpenOrders    int64 `json:"open_orders"`
		TotalOrders   int64 `json:"total_orders"`
		LowStock      int64 `json:"low_stock"`
		OutOfStock    int64 `json:"out_of_stock"`
		OpenTickets   int64 `json:"open_tickets"`
		PendingPickup int64 `json:"ready_for_pickup"`
	}
	h.DB.Raw(`SELECT (SELECT count(*) FROM customers) AS customers,
	  (SELECT count(*) FROM products WHERE deleted_at IS NULL AND status = 'active') AS products,
	  (SELECT count(*) FROM orders WHERE status IN ('pending','paid','processing','ready','shipped')) AS open_orders,
	  (SELECT count(*) FROM orders WHERE status NOT IN ('cancelled')) AS total_orders,
	  (SELECT count(*) FROM inventory i JOIN products p ON p.id = i.product_id WHERE p.deleted_at IS NULL AND p.status='active' AND p.track_inventory AND i.quantity <= p.low_stock_threshold) AS low_stock,
	  (SELECT count(*) FROM inventory i JOIN products p ON p.id = i.product_id WHERE p.deleted_at IS NULL AND p.status='active' AND p.track_inventory AND i.quantity = 0) AS out_of_stock,
	  (SELECT count(*) FROM support_tickets WHERE status = 'open') AS open_tickets,
	  (SELECT count(*) FROM orders WHERE status = 'ready') AS pending_pickup`).Scan(&counts)
	out["counts"] = counts
	low := []struct {
		ProductID int64  `json:"product_id"`
		Name      string `json:"name"`
		SKU       string `json:"sku"`
		Quantity  int    `json:"quantity"`
		Threshold int    `json:"threshold"`
	}{}
	h.DB.Raw(`SELECT p.id AS product_id, p.name, p.sku, i.quantity, p.low_stock_threshold AS threshold FROM inventory i JOIN products p ON p.id = i.product_id
	  WHERE p.deleted_at IS NULL AND p.status='active' AND p.track_inventory AND i.quantity <= p.low_stock_threshold ORDER BY i.quantity, p.name LIMIT 10`).Scan(&low)
	out["low_stock_items"] = low
	var app struct {
		DailySalesTarget float64 `json:"daily_sales_target"`
	}
	_ = settings.Get(h.DB, "app", &app)
	out["daily_target"] = app.DailySalesTarget
	if fin {
		var inv struct {
			Cost   float64 `json:"cost_value"`
			Retail float64 `json:"retail_value"`
			Units  int64   `json:"units"`
		}
		h.DB.Raw(`SELECT COALESCE(SUM(i.quantity * p.purchase_price),0) AS cost, COALESCE(SUM(i.quantity * COALESCE(p.sale_price,p.selling_price)),0) AS retail, COALESCE(SUM(i.quantity),0) AS units
		  FROM inventory i JOIN products p ON p.id = i.product_id WHERE p.deleted_at IS NULL AND p.status <> 'archived'`).Scan(&inv)
		out["inventory_value"] = inv
		var exp float64
		h.DB.Raw(`SELECT COALESCE(SUM(amount),0) FROM expenses WHERE incurred_on BETWEEN ? AND ?`, monthStart, today).Scan(&exp)
		out["month_expenses"] = exp
	}
	httpx.OK(c, out)
}

func (h *Handler) sales(c *gin.Context) {
	from, to := period(c)
	fin := middleware.Current(c).Can("reports.financial")
	httpx.OK(c, gin.H{"from": from, "to": to, "group": c.DefaultQuery("group", "day"), "totals": h.totals(from, to, fin), "series": h.series(from, to, c.DefaultQuery("group", "day"), fin)})
}

func (h *Handler) bestSellers(c *gin.Context) {
	from, to := period(c)
	out := h.sellers(from, to, 20, "units")
	if !middleware.Current(c).Can("reports.financial") {
		for i := range out {
			out[i].Cost, out[i].Profit, out[i].Margin = 0, 0, 0
		}
	}
	httpx.OK(c, out)
}

type catRow struct {
	Category string  `json:"category"`
	Units    int64   `json:"units"`
	Revenue  float64 `json:"revenue"`
	Profit   float64 `json:"profit,omitempty"`
}

func (h *Handler) categories(from, to string) []catRow {
	out := []catRow{}
	h.DB.Raw(`SELECT pc.name AS category, SUM(oi.quantity) AS units, SUM(oi.line_total) AS revenue, SUM(oi.line_total - oi.unit_cost*oi.quantity) AS profit
	  FROM order_items oi JOIN sales s ON s.order_id = oi.order_id JOIN products p ON p.id = oi.product_id JOIN product_categories pc ON pc.id = p.category_id
	  WHERE `+saleDay+` BETWEEN ? AND ? GROUP BY pc.name ORDER BY revenue DESC`, from, to).Scan(&out)
	return out
}

func (h *Handler) byCategory(c *gin.Context) {
	from, to := period(c)
	out := h.categories(from, to)
	if !middleware.Current(c).Can("reports.financial") {
		for i := range out {
			out[i].Profit = 0
		}
	}
	httpx.OK(c, out)
}

func (h *Handler) financial(c *gin.Context) {
	from, to := period(c)
	t := h.totals(from, to, true)
	exp := []struct {
		Category string  `json:"category"`
		Amount   float64 `json:"amount"`
	}{}
	h.DB.Raw(`SELECT category, SUM(amount) AS amount FROM expenses WHERE incurred_on BETWEEN ? AND ? GROUP BY category ORDER BY amount DESC`, from, to).Scan(&exp)
	var expTotal float64
	for _, e := range exp {
		expTotal += e.Amount
	}
	net := httpx.R2(t.GrossProfit - expTotal - t.Refunds)
	httpx.OK(c, gin.H{"from": from, "to": to, "revenue": t.Revenue, "cost_of_goods": t.Cost, "gross_profit": t.GrossProfit, "margin_percent": t.Margin,
		"refunds": t.Refunds, "expenses": httpx.R2(expTotal), "expenses_by_category": exp, "net_profit": net, "tax_collected": t.Tax,
		"series": h.series(from, to, c.DefaultQuery("group", "month"), true), "by_category": h.categories(from, to)})
}

func (h *Handler) productProfit(c *gin.Context) {
	from, to := period(c)
	httpx.OK(c, h.sellers(from, to, 500, "profit"))
}

type taxRow struct {
	Period    string  `json:"period"`
	Taxable   float64 `json:"taxable_sales"`
	Tax       float64 `json:"tax_collected"`
	Orders    int64   `json:"orders"`
	AvgRate   float64 `json:"average_rate"`
	InStore   float64 `json:"in_store_tax"`
	OnlineTax float64 `json:"online_tax"`
}

func (h *Handler) taxRows(from, to, group string) []taxRow {
	trunc := map[string]string{"day": "day", "week": "week", "month": "month", "year": "year"}[group]
	if trunc == "" {
		trunc = "month"
	}
	out := []taxRow{}
	h.DB.Raw(`SELECT to_char(date_trunc('`+trunc+`', s.sold_at AT TIME ZONE '`+tz+`'), 'YYYY-MM-DD') AS period, SUM(s.subtotal) AS taxable, SUM(s.tax_total) AS tax,
	  COUNT(*) AS orders, CASE WHEN SUM(s.subtotal) > 0 THEN ROUND(SUM(s.tax_total)/SUM(s.subtotal), 4) ELSE 0 END AS avg_rate,
	  COALESCE(SUM(s.tax_total) FILTER (WHERE s.channel='in_store'),0) AS in_store, COALESCE(SUM(s.tax_total) FILTER (WHERE s.channel='online'),0) AS online_tax
	  FROM sales s WHERE `+saleDay+` BETWEEN ? AND ? GROUP BY 1 ORDER BY 1`, from, to).Scan(&out)
	return out
}

func (h *Handler) tax(c *gin.Context) {
	from, to := period(c)
	rows := h.taxRows(from, to, c.DefaultQuery("group", "month"))
	var total, taxable float64
	for _, r := range rows {
		total += r.Tax
		taxable += r.Taxable
	}
	httpx.OK(c, gin.H{"from": from, "to": to, "rows": rows, "total_tax": httpx.R2(total), "taxable_sales": httpx.R2(taxable)})
}

// export streams a report as CSV or XLSX. type: sales | products | tax | inventory | orders.
func (h *Handler) export(c *gin.Context) {
	from, to := period(c)
	typ, format := c.DefaultQuery("type", "sales"), c.DefaultQuery("format", "csv")
	fin := middleware.Current(c).Can("reports.financial")
	if (typ == "products" || typ == "tax") && !fin {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	var head []string
	var rows [][]any
	switch typ {
	case "sales":
		head = []string{"Period", "Orders", "Revenue"}
		if fin {
			head = append(head, "Gross profit")
		}
		for _, p := range h.series(from, to, c.DefaultQuery("group", "day"), fin) {
			r := []any{p.Period, p.Orders, p.Revenue}
			if fin {
				r = append(r, p.GrossProfit)
			}
			rows = append(rows, r)
		}
	case "products":
		head = []string{"SKU", "Product", "Units", "Revenue", "Cost", "Profit", "Margin %"}
		for _, s := range h.sellers(from, to, 5000, "profit") {
			rows = append(rows, []any{s.SKU, s.Name, s.Units, s.Revenue, s.Cost, s.Profit, s.Margin})
		}
	case "tax":
		head = []string{"Period", "Orders", "Taxable sales", "Tax collected", "Average rate", "In-store tax", "Online tax"}
		for _, t := range h.taxRows(from, to, c.DefaultQuery("group", "month")) {
			rows = append(rows, []any{t.Period, t.Orders, t.Taxable, t.Tax, t.AvgRate, t.InStore, t.OnlineTax})
		}
	case "inventory":
		head = []string{"SKU", "Product", "Brand", "Location", "Quantity", "Low stock threshold"}
		if fin {
			head = append(head, "Unit cost", "Stock value (cost)")
		}
		var inv []struct {
			SKU, Name, Brand, Location string
			Quantity, Threshold        int
			Cost                       float64
		}
		h.DB.Raw(`SELECT p.sku, p.name, p.brand, i.location, i.quantity, p.low_stock_threshold AS threshold, p.purchase_price AS cost FROM inventory i JOIN products p ON p.id = i.product_id WHERE p.deleted_at IS NULL ORDER BY p.name`).Scan(&inv)
		for _, i := range inv {
			r := []any{i.SKU, i.Name, i.Brand, i.Location, i.Quantity, i.Threshold}
			if fin {
				r = append(r, i.Cost, httpx.R2(i.Cost*float64(i.Quantity)))
			}
			rows = append(rows, r)
		}
	case "orders":
		head = []string{"Order", "Placed", "Channel", "Status", "Payment", "Customer", "Subtotal", "Tax", "Total"}
		var os []models.Order
		h.DB.Where("(placed_at AT TIME ZONE '"+tz+"')::date BETWEEN ? AND ?", from, to).Order("placed_at").Find(&os)
		for _, o := range os {
			rows = append(rows, []any{o.OrderNumber, o.PlacedAt.Format(time.RFC3339), o.Channel, o.Status, o.PaymentStatus, o.ContactName, o.Subtotal, o.TaxTotal, o.GrandTotal})
		}
	default:
		httpx.Fail(c, httpx.BadRequest("unknown report type"))
		return
	}
	name := fmt.Sprintf("vartique-%s-%s-to-%s", typ, from, to)
	audit.Log(h.DB, c, "report.exported", "report", 0, gin.H{"type": typ, "format": format, "from": from, "to": to})
	if format == "xlsx" {
		f := excelize.NewFile()
		defer f.Close()
		sh := "Report"
		f.SetSheetName("Sheet1", sh)
		bold, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
		for i, v := range head {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sh, cell, v)
			f.SetCellStyle(sh, cell, cell, bold)
		}
		for r, row := range rows {
			for i, v := range row {
				cell, _ := excelize.CoordinatesToCellName(i+1, r+2)
				f.SetCellValue(sh, cell, v)
			}
		}
		c.Header("Content-Disposition", `attachment; filename="`+name+`.xlsx"`)
		c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		c.Status(http.StatusOK)
		_ = f.Write(c.Writer)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`.csv"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	w := csv.NewWriter(c.Writer)
	_ = w.Write(head)
	for _, row := range rows {
		rec := make([]string, len(row))
		for i, v := range row {
			s := fmt.Sprint(v)
			if str, ok := v.(string); ok && str != "" && strings.ContainsRune("=+-@", rune(str[0])) {
				s = "'" + str // neutralise spreadsheet formula injection
			}
			rec[i] = s
		}
		_ = w.Write(rec)
	}
	w.Flush()
}

func (h *Handler) expenses(c *gin.Context) {
	from, to := period(c)
	out := []models.Expense{}
	h.DB.Where("incurred_on BETWEEN ? AND ?", from, to).Order("incurred_on DESC, id DESC").Find(&out)
	httpx.OK(c, out)
}

func (h *Handler) addExpense(c *gin.Context) {
	var e models.Expense
	if err := httpx.Bind(c, &e); err != nil {
		httpx.Fail(c, err)
		return
	}
	if _, err := time.Parse("2006-01-02", e.IncurredOn); err != nil {
		e.IncurredOn = time.Now().Format("2006-01-02")
	}
	uid := c.GetInt64("user_id")
	e.ID, e.CreatedBy, e.Amount = 0, &uid, httpx.R2(e.Amount)
	if err := h.DB.Create(&e).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "expense.created", "expense", e.ID, e)
	httpx.Created(c, e)
}

func (h *Handler) deleteExpense(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.DB.Delete(&models.Expense{}, id).RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	audit.Log(h.DB, c, "expense.deleted", "expense", id, nil)
	httpx.OK(c, gin.H{"deleted": id})
}

func (h *Handler) auditLogs(c *gin.Context) {
	page, per := httpx.Page(c, 50, 200)
	q := h.DB.Model(&models.AuditLog{}).Preload("User", func(db *gorm.DB) *gorm.DB { return db.Unscoped().Select("id, email, first_name, last_name") })
	if v := c.Query("action"); v != "" {
		q = q.Where("action LIKE ?", v+"%")
	}
	if v := c.Query("user_id"); v != "" {
		q = q.Where("user_id = ?", v)
	}
	if v := c.Query("entity"); v != "" {
		q = q.Where("entity = ?", v)
	}
	out := []models.AuditLog{}
	total, err := httpx.Paginate(q.Order("created_at DESC, id DESC"), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}
