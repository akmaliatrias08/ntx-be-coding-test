CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'customer',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS restaurants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID REFERENCES users(id),
    name VARCHAR(255) NOT NULL,
    address TEXT,
    is_open BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS menu_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id UUID REFERENCES restaurants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    price BIGINT NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    restaurant_id UUID REFERENCES restaurants(id),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    total_price BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID REFERENCES orders(id),
    menu_item_id UUID REFERENCES menu_items(id),
    quantity INT NOT NULL,
    price BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS wallets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE REFERENCES users(id),
    balance BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id UUID REFERENCES wallets(id),
    order_id UUID REFERENCES orders(id),
    type VARCHAR(50) NOT NULL,
    amount BIGINT NOT NULL,
    idempotency_key VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW()
);

-- =============================================================
-- SEED DATA
-- All passwords: password123
-- =============================================================

INSERT INTO users (id, email, password_hash, name, role) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'budi@ntx.com',  crypt('password123', gen_salt('bf', 10)), 'Budi Santoso',  'customer'),
    ('a0000000-0000-0000-0000-000000000002', 'siti@ntx.com',  crypt('password123', gen_salt('bf', 10)), 'Siti Rahayu',   'customer'),
    ('a0000000-0000-0000-0000-000000000003', 'andi@ntx.com',  crypt('password123', gen_salt('bf', 10)), 'Andi Wijaya',   'owner'),
    ('a0000000-0000-0000-0000-000000000004', 'dewi@ntx.com',  crypt('password123', gen_salt('bf', 10)), 'Dewi Kusuma',   'owner')
ON CONFLICT (id) DO NOTHING;

INSERT INTO restaurants (id, owner_id, name, address, is_open) VALUES
    ('b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000003', 'Warung Makan Andi', 'Jl. Sudirman No. 10, Jakarta',   true),
    ('b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000004', 'Rumah Makan Dewi',  'Jl. Gatot Subroto No. 5, Jakarta', true)
ON CONFLICT (id) DO NOTHING;

-- price in rupiah (integer), stock seeded into DB only.
-- Redis stock:{menu_id} keys are NOT seeded here — SQL cannot write to Redis.
-- These seeded items cannot be ordered until their Redis stock key exists.
-- Items created via POST /restaurants/:id/menu seed their own Redis key automatically.
INSERT INTO menu_items (id, restaurant_id, name, price, stock) VALUES
    ('c0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'Nasi Goreng Spesial', 15000, 20),
    ('c0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000001', 'Ayam Bakar Madu',     25000, 15),
    ('c0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000001', 'Es Teh Manis',         5000, 50),
    ('c0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', 'Soto Ayam Lamongan',  18000, 20),
    ('c0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000002', 'Rendang Padang',      35000, 10),
    ('c0000000-0000-0000-0000-000000000006', 'b0000000-0000-0000-0000-000000000002', 'Jus Alpukat',         12000, 30)
ON CONFLICT (id) DO NOTHING;

-- two completed orders (both done — no orphan pending orders in queue)
INSERT INTO orders (id, user_id, restaurant_id, status, total_price) VALUES
    ('d0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'done', 45000),
    ('d0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000002', 'done', 53000)
ON CONFLICT (id) DO NOTHING;

-- order 1: Nasi Goreng x2 (30000) + Es Teh Manis x3 (15000)
-- order 2: Soto Ayam x1 (18000) + Rendang x1 (35000)
INSERT INTO order_items (id, order_id, menu_item_id, quantity, price) VALUES
    ('e0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000001', 2, 15000),
    ('e0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000003', 3,  5000),
    ('e0000000-0000-0000-0000-000000000003', 'd0000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000004', 1, 18000),
    ('e0000000-0000-0000-0000-000000000004', 'd0000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000005', 1, 35000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO wallets (id, user_id, balance) VALUES
    ('f0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 155000),
    ('f0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000002', 147000),
    ('f0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000003',      0),
    ('f0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000004',      0)
ON CONFLICT (id) DO NOTHING;

-- budi: topup 200000, paid 45000 → balance 155000
-- siti: topup 200000, paid 53000 → balance 147000
INSERT INTO transactions (id, wallet_id, order_id, type, amount) VALUES
    ('g0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000001', NULL,                                    'topup',   200000),
    ('g0000000-0000-0000-0000-000000000002', 'f0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001', 'payment',  45000),
    ('g0000000-0000-0000-0000-000000000003', 'f0000000-0000-0000-0000-000000000002', NULL,                                    'topup',   200000),
    ('g0000000-0000-0000-0000-000000000004', 'f0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000002', 'payment',  53000)
ON CONFLICT (id) DO NOTHING;
