DROP SEQUENCE IF EXISTS order_number_seq;
DROP TABLE IF EXISTS store_settings, audit_logs, support_tickets, wishlist_items, expenses, sales, refunds, shipments, payments,
  order_items, orders, tax_rates, inventory_transactions, inventory, product_images, product_variants, products, suppliers,
  product_categories, addresses, customers, refresh_tokens, users, role_permissions, permissions, roles CASCADE;
