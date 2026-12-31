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
