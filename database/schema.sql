-- Consolidated schema (reference only). The source of truth is backend/migrations/*.up.sql.
-- Vartique World core schema
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE roles (
  id          BIGSERIAL PRIMARY KEY,
  name        VARCHAR(32)  NOT NULL UNIQUE,
  description TEXT         NOT NULL DEFAULT '',
  created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE permissions (
  id          BIGSERIAL PRIMARY KEY,
  code        VARCHAR(64) NOT NULL UNIQUE,
  description TEXT        NOT NULL DEFAULT '',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE role_permissions (
  role_id       BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_id BIGINT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE users (
  id            BIGSERIAL PRIMARY KEY,
  email         VARCHAR(255) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  first_name    VARCHAR(100) NOT NULL DEFAULT '',
  last_name     VARCHAR(100) NOT NULL DEFAULT '',
  phone         VARCHAR(40)  NOT NULL DEFAULT '',
  role_id       BIGINT       NOT NULL REFERENCES roles(id),
  is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
  last_login_at TIMESTAMPTZ,
  created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
  deleted_at    TIMESTAMPTZ
);
CREATE UNIQUE INDEX users_email_uq ON users (lower(email)) WHERE deleted_at IS NULL;
CREATE INDEX users_role_idx ON users (role_id);

CREATE TABLE refresh_tokens (
  id         BIGSERIAL PRIMARY KEY,
  user_id    BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash CHAR(64)    NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  user_agent VARCHAR(255) NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);

CREATE TABLE customers (
  id         BIGSERIAL PRIMARY KEY,
  user_id    BIGINT UNIQUE REFERENCES users(id) ON DELETE SET NULL,
  first_name VARCHAR(100) NOT NULL DEFAULT '',
  last_name  VARCHAR(100) NOT NULL DEFAULT '',
  email      VARCHAR(255) NOT NULL DEFAULT '',
  phone      VARCHAR(40)  NOT NULL DEFAULT '',
  notes      TEXT         NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX customers_email_idx ON customers (lower(email));
CREATE INDEX customers_phone_idx ON customers (phone);

CREATE TABLE addresses (
  id          BIGSERIAL PRIMARY KEY,
  customer_id BIGINT       NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
  label       VARCHAR(50)  NOT NULL DEFAULT 'Home',
  line1       VARCHAR(255) NOT NULL,
  line2       VARCHAR(255) NOT NULL DEFAULT '',
  city        VARCHAR(100) NOT NULL,
  state       VARCHAR(50)  NOT NULL,
  postal_code VARCHAR(20)  NOT NULL,
  country     VARCHAR(2)   NOT NULL DEFAULT 'US',
  is_default  BOOLEAN      NOT NULL DEFAULT FALSE,
  created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX addresses_customer_idx ON addresses (customer_id);

CREATE TABLE product_categories (
  id         BIGSERIAL PRIMARY KEY,
  name       VARCHAR(100) NOT NULL,
  slug       VARCHAR(100) NOT NULL UNIQUE,
  parent_id  BIGINT REFERENCES product_categories(id) ON DELETE SET NULL,
  sort_order INT          NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX product_categories_parent_idx ON product_categories (parent_id);

CREATE TABLE suppliers (
  id           BIGSERIAL PRIMARY KEY,
  name         VARCHAR(150) NOT NULL,
  contact_name VARCHAR(100) NOT NULL DEFAULT '',
  email        VARCHAR(255) NOT NULL DEFAULT '',
  phone        VARCHAR(40)  NOT NULL DEFAULT '',
  address      TEXT         NOT NULL DEFAULT '',
  notes        TEXT         NOT NULL DEFAULT '',
  is_active    BOOLEAN      NOT NULL DEFAULT TRUE,
  created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE products (
  id                  BIGSERIAL PRIMARY KEY,
  sku                 VARCHAR(64)  NOT NULL UNIQUE,
  barcode             VARCHAR(64) UNIQUE,
  name                VARCHAR(255) NOT NULL,
  slug                VARCHAR(255) NOT NULL UNIQUE,
  description         TEXT         NOT NULL DEFAULT '',
  category_id         BIGINT       NOT NULL REFERENCES product_categories(id),
  supplier_id         BIGINT REFERENCES suppliers(id) ON DELETE SET NULL,
  brand               VARCHAR(100) NOT NULL DEFAULT '',
  purchase_price      NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (purchase_price >= 0),
  selling_price       NUMERIC(12,2) NOT NULL CHECK (selling_price >= 0),
  sale_price          NUMERIC(12,2) CHECK (sale_price >= 0),
  is_dubai            BOOLEAN      NOT NULL DEFAULT FALSE,
  promo_group         VARCHAR(32)  NOT NULL DEFAULT '' CHECK (promo_group IN ('', 'magnet_b5g1', 'value_3for24')),
  is_listed           BOOLEAN      NOT NULL DEFAULT TRUE,
  track_inventory     BOOLEAN      NOT NULL DEFAULT TRUE,
  status              VARCHAR(16)  NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'draft', 'archived')),
  low_stock_threshold INT          NOT NULL DEFAULT 3 CHECK (low_stock_threshold >= 0),
  created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
  deleted_at          TIMESTAMPTZ
);
CREATE INDEX products_category_idx ON products (category_id);
CREATE INDEX products_status_idx ON products (status) WHERE deleted_at IS NULL;
CREATE INDEX products_brand_idx ON products (brand);
CREATE INDEX products_name_trgm ON products USING gin (name gin_trgm_ops);

CREATE TABLE product_variants (
  id            BIGSERIAL PRIMARY KEY,
  product_id    BIGINT       NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  sku           VARCHAR(64)  NOT NULL UNIQUE,
  name          VARCHAR(150) NOT NULL,
  selling_price NUMERIC(12,2) CHECK (selling_price >= 0),
  is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
  created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX product_variants_product_idx ON product_variants (product_id);

CREATE TABLE product_images (
  id         BIGSERIAL PRIMARY KEY,
  product_id BIGINT       NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  url        VARCHAR(500) NOT NULL,
  alt        VARCHAR(255) NOT NULL DEFAULT '',
  sort_order INT          NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX product_images_product_idx ON product_images (product_id, sort_order);

CREATE TABLE inventory (
  id         BIGSERIAL PRIMARY KEY,
  product_id BIGINT      NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  variant_id BIGINT REFERENCES product_variants(id) ON DELETE CASCADE,
  location   VARCHAR(50) NOT NULL DEFAULT 'store',
  quantity   INT         NOT NULL DEFAULT 0 CHECK (quantity >= 0),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX inventory_item_location_uq ON inventory (product_id, COALESCE(variant_id, 0), location);

CREATE TABLE inventory_transactions (
  id              BIGSERIAL PRIMARY KEY,
  inventory_id    BIGINT      NOT NULL REFERENCES inventory(id) ON DELETE CASCADE,
  product_id      BIGINT      NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  type            VARCHAR(20) NOT NULL CHECK (type IN ('receive','sale','adjustment','damage','transfer_in','transfer_out','return','cancel')),
  quantity_change INT         NOT NULL,
  quantity_after  INT         NOT NULL CHECK (quantity_after >= 0),
  unit_cost       NUMERIC(12,2),
  supplier_id     BIGINT REFERENCES suppliers(id) ON DELETE SET NULL,
  reference_type  VARCHAR(30) NOT NULL DEFAULT '',
  reference_id    BIGINT,
  note            TEXT        NOT NULL DEFAULT '',
  created_by      BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX inventory_tx_product_idx ON inventory_transactions (product_id, created_at DESC);
CREATE INDEX inventory_tx_reference_idx ON inventory_transactions (reference_type, reference_id);

CREATE TABLE tax_rates (
  id         BIGSERIAL PRIMARY KEY,
  name       VARCHAR(100) NOT NULL,
  region     VARCHAR(50)  NOT NULL DEFAULT '',
  rate       NUMERIC(6,4) NOT NULL CHECK (rate >= 0 AND rate < 1),
  is_default BOOLEAN      NOT NULL DEFAULT FALSE,
  is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX tax_rates_one_default ON tax_rates (is_default) WHERE is_default;

CREATE TABLE orders (
  id                 BIGSERIAL PRIMARY KEY,
  order_number       VARCHAR(20)  NOT NULL UNIQUE,
  customer_id        BIGINT REFERENCES customers(id) ON DELETE SET NULL,
  user_id            BIGINT REFERENCES users(id) ON DELETE SET NULL,
  channel            VARCHAR(16)  NOT NULL DEFAULT 'online' CHECK (channel IN ('online','in_store')),
  status             VARCHAR(16)  NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid','processing','ready','shipped','delivered','completed','cancelled','refunded')),
  payment_status     VARCHAR(20)  NOT NULL DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid','pending','paid','failed','refunded','partially_refunded')),
  fulfillment_method VARCHAR(16)  NOT NULL DEFAULT 'pickup' CHECK (fulfillment_method IN ('pickup','delivery')),
  fulfillment_status VARCHAR(20)  NOT NULL DEFAULT 'unfulfilled' CHECK (fulfillment_status IN ('unfulfilled','preparing','ready','out_for_delivery','fulfilled','returned')),
  contact_name       VARCHAR(200) NOT NULL DEFAULT '',
  contact_email      VARCHAR(255) NOT NULL DEFAULT '',
  contact_phone      VARCHAR(40)  NOT NULL DEFAULT '',
  ship_line1         VARCHAR(255) NOT NULL DEFAULT '',
  ship_line2         VARCHAR(255) NOT NULL DEFAULT '',
  ship_city          VARCHAR(100) NOT NULL DEFAULT '',
  ship_state         VARCHAR(50)  NOT NULL DEFAULT '',
  ship_postal_code   VARCHAR(20)  NOT NULL DEFAULT '',
  subtotal           NUMERIC(12,2) NOT NULL DEFAULT 0,
  discount_total     NUMERIC(12,2) NOT NULL DEFAULT 0,
  tax_rate           NUMERIC(6,4)  NOT NULL DEFAULT 0,
  tax_total          NUMERIC(12,2) NOT NULL DEFAULT 0,
  shipping_total     NUMERIC(12,2) NOT NULL DEFAULT 0,
  grand_total        NUMERIC(12,2) NOT NULL DEFAULT 0,
  cost_total         NUMERIC(12,2) NOT NULL DEFAULT 0,
  idempotency_key    VARCHAR(64) UNIQUE,
  notes              TEXT         NOT NULL DEFAULT '',
  placed_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
  created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX orders_customer_idx ON orders (customer_id, placed_at DESC);
CREATE INDEX orders_status_idx ON orders (status, placed_at DESC);
CREATE INDEX orders_placed_idx ON orders (placed_at);

CREATE TABLE order_items (
  id            BIGSERIAL PRIMARY KEY,
  order_id      BIGINT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  product_id    BIGINT        NOT NULL REFERENCES products(id),
  variant_id    BIGINT REFERENCES product_variants(id),
  sku           VARCHAR(64)   NOT NULL,
  name          VARCHAR(255)  NOT NULL,
  quantity      INT           NOT NULL CHECK (quantity > 0),
  unit_price    NUMERIC(12,2) NOT NULL,
  list_price    NUMERIC(12,2) NOT NULL,
  unit_cost     NUMERIC(12,2) NOT NULL DEFAULT 0,
  line_discount NUMERIC(12,2) NOT NULL DEFAULT 0,
  line_total    NUMERIC(12,2) NOT NULL
);
CREATE INDEX order_items_order_idx ON order_items (order_id);
CREATE INDEX order_items_product_idx ON order_items (product_id);

CREATE TABLE payments (
  id           BIGSERIAL PRIMARY KEY,
  order_id     BIGINT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  provider     VARCHAR(20)   NOT NULL,
  provider_ref VARCHAR(255)  NOT NULL DEFAULT '',
  method       VARCHAR(30)   NOT NULL DEFAULT 'card',
  amount       NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
  currency     CHAR(3)       NOT NULL DEFAULT 'USD',
  status       VARCHAR(16)   NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','succeeded','failed','refunded','cancelled')),
  created_at   TIMESTAMPTZ   NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX payments_order_idx ON payments (order_id);
CREATE UNIQUE INDEX payments_provider_ref_uq ON payments (provider, provider_ref) WHERE provider_ref <> '';

CREATE TABLE shipments (
  id              BIGSERIAL PRIMARY KEY,
  order_id        BIGINT       NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  method          VARCHAR(20)  NOT NULL DEFAULT 'local_delivery',
  carrier         VARCHAR(50)  NOT NULL DEFAULT '',
  tracking_number VARCHAR(100) NOT NULL DEFAULT '',
  status          VARCHAR(20)  NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','out_for_delivery','delivered','failed')),
  shipped_at      TIMESTAMPTZ,
  delivered_at    TIMESTAMPTZ,
  created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX shipments_order_idx ON shipments (order_id);

CREATE TABLE refunds (
  id         BIGSERIAL PRIMARY KEY,
  order_id   BIGINT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  payment_id BIGINT REFERENCES payments(id) ON DELETE SET NULL,
  amount     NUMERIC(12,2) NOT NULL CHECK (amount > 0),
  reason     TEXT          NOT NULL DEFAULT '',
  restock    BOOLEAN       NOT NULL DEFAULT TRUE,
  status     VARCHAR(16)   NOT NULL DEFAULT 'completed' CHECK (status IN ('pending','completed','failed')),
  created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX refunds_order_idx ON refunds (order_id);

CREATE TABLE sales (
  id           BIGSERIAL PRIMARY KEY,
  order_id     BIGINT UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
  channel      VARCHAR(16)   NOT NULL CHECK (channel IN ('online','in_store')),
  customer_id  BIGINT REFERENCES customers(id) ON DELETE SET NULL,
  sold_by      BIGINT REFERENCES users(id) ON DELETE SET NULL,
  subtotal     NUMERIC(12,2) NOT NULL,
  tax_total    NUMERIC(12,2) NOT NULL,
  grand_total  NUMERIC(12,2) NOT NULL,
  cost_total   NUMERIC(12,2) NOT NULL,
  gross_profit NUMERIC(12,2) NOT NULL,
  sold_at      TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX sales_sold_at_idx ON sales (sold_at);

CREATE TABLE expenses (
  id          BIGSERIAL PRIMARY KEY,
  category    VARCHAR(50)   NOT NULL,
  description TEXT          NOT NULL DEFAULT '',
  amount      NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
  incurred_on DATE          NOT NULL DEFAULT CURRENT_DATE,
  created_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX expenses_incurred_idx ON expenses (incurred_on);

CREATE TABLE wishlist_items (
  customer_id BIGINT      NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
  product_id  BIGINT      NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (customer_id, product_id)
);

CREATE TABLE support_tickets (
  id          BIGSERIAL PRIMARY KEY,
  customer_id BIGINT REFERENCES customers(id) ON DELETE SET NULL,
  order_id    BIGINT REFERENCES orders(id) ON DELETE SET NULL,
  subject     VARCHAR(200) NOT NULL,
  message     TEXT         NOT NULL,
  status      VARCHAR(16)  NOT NULL DEFAULT 'open' CHECK (status IN ('open','answered','closed')),
  reply       TEXT         NOT NULL DEFAULT '',
  replied_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX support_tickets_status_idx ON support_tickets (status, created_at DESC);

CREATE TABLE audit_logs (
  id         BIGSERIAL PRIMARY KEY,
  user_id    BIGINT REFERENCES users(id) ON DELETE SET NULL,
  action     VARCHAR(64) NOT NULL,
  entity     VARCHAR(64) NOT NULL DEFAULT '',
  entity_id  BIGINT,
  details    JSONB       NOT NULL DEFAULT '{}'::jsonb,
  ip         VARCHAR(64) NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_created_idx ON audit_logs (created_at DESC);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity, entity_id);

CREATE TABLE store_settings (
  key        VARCHAR(64) PRIMARY KEY,
  value      JSONB       NOT NULL,
  updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE SEQUENCE order_number_seq START 100001;
-- Roles, permissions and default store configuration
INSERT INTO roles (name, description) VALUES
  ('ADMIN', 'Full system access'),
  ('MANAGER', 'Daily retail operations; permissions configurable by an admin'),
  ('CUSTOMER', 'Online shopper');

INSERT INTO permissions (code, description) VALUES
  ('dashboard.view',     'View operational dashboard'),
  ('users.manage',       'Create, edit, deactivate users and reset passwords'),
  ('roles.manage',       'Configure role permissions'),
  ('products.view',      'View products incl. purchase price'),
  ('products.create',    'Add products'),
  ('products.update',    'Edit product information and availability'),
  ('products.price',     'Change selling and promotional prices'),
  ('products.delete',    'Delete/archive products'),
  ('categories.manage',  'Manage product categories'),
  ('inventory.view',     'View stock and inventory history'),
  ('inventory.receive',  'Receive new stock'),
  ('inventory.adjust',   'Adjust stock and record damage'),
  ('inventory.transfer', 'Transfer stock between locations'),
  ('suppliers.view',     'View suppliers'),
  ('suppliers.manage',   'Manage suppliers'),
  ('orders.view',        'View orders'),
  ('orders.update',      'Process orders and update fulfillment'),
  ('orders.cancel',      'Cancel orders'),
  ('orders.refund',      'Refund orders and manage returns'),
  ('payments.view',      'View payment information'),
  ('customers.view',     'View customer profiles and purchase history'),
  ('sales.record',       'Record in-store sales'),
  ('sales.view',         'View sales'),
  ('reports.view',       'View operational sales reports'),
  ('reports.financial',  'View financial reports: cost, profit, expenses, tax'),
  ('expenses.manage',    'Record expenses'),
  ('settings.manage',    'Manage store, tax, shipping and payment settings'),
  ('audit.view',         'View audit logs'),
  ('support.manage',     'Answer customer support tickets');

-- ADMIN gets every permission
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.name = 'ADMIN';

-- MANAGER defaults (admins can change these from the dashboard)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN (
  'dashboard.view','products.view','products.update','inventory.view','inventory.receive','inventory.adjust',
  'suppliers.view','orders.view','orders.update','orders.cancel','customers.view','sales.record','sales.view',
  'reports.view','support.manage')
WHERE r.name = 'MANAGER';

INSERT INTO tax_rates (name, region, rate, is_default) VALUES ('Virginia sales tax', 'VA', 0.0600, TRUE);

INSERT INTO product_categories (id, name, slug, parent_id, sort_order) VALUES
  (1, 'Perfumes', 'perfume', NULL, 1),
  (2, 'Souvenirs & Gifts', 'souvenir', NULL, 2),
  (3, 'Dubai Perfumes', 'dubai-perfumes', 1, 1),
  (4, 'Designer & Other Perfumes', 'designer-perfumes', 1, 2),
  (5, 'Value Perfumes (3 for $24)', 'value-perfumes', 1, 3),
  (6, 'Magnets', 'magnets', 2, 1),
  (7, 'Gifts & Décor', 'gifts-decor', 2, 2);
SELECT setval('product_categories_id_seq', 7);

INSERT INTO store_settings (key, value) VALUES
  ('store',    '{"name":"Vartique World","legal_name":"Vartique World LLC","phone":"(240) 992-9502","email":"info@vartiqueworld.com","address":"Springfield Town Center, upper level, Springfield, VA 22150","hours":"Mon–Sat 10 AM–9 PM, Sun 11 AM–7 PM"}'),
  ('shipping', '{"pickup_enabled":true,"local_delivery_enabled":true,"free_delivery_min":50,"delivery_radius_miles":10,"delivery_fee":0}'),
  ('payments', '{"provider":"stripe","currency":"USD","pay_in_store_enabled":true}'),
  ('promotions','{"holiday_sale_percent":20,"magnet_unit_price":6.99,"value_unit_price":9.99}'),
  ('app',      '{"daily_sales_target":500,"low_stock_default":3,"exchange_days":5}');
