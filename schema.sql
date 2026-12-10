CREATE DATABASE coffee_shop_db;
\c coffee_shop_db

CREATE TABLE customers (
    customer_id SERIAL PRIMARY KEY,
    full_name VARCHAR(120) NOT NULL,
    phone VARCHAR(25) UNIQUE NOT NULL,
    bonus_points INT NOT NULL DEFAULT 0
);

CREATE TABLE baristas (
    barista_id SERIAL PRIMARY KEY,
    full_name VARCHAR(120) NOT NULL,
    shift_role VARCHAR(50) NOT NULL
);

CREATE TABLE menu_items (
    item_id SERIAL PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL,
    price NUMERIC(10, 2) NOT NULL CHECK (price > 0)
);

CREATE TABLE orders (
    order_id SERIAL PRIMARY KEY,
    customer_id INT NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    barista_id INT NOT NULL REFERENCES baristas(barista_id) ON DELETE RESTRICT,
    order_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(30) NOT NULL DEFAULT 'paid'
);

CREATE TABLE order_items (
    order_item_id SERIAL PRIMARY KEY,
    order_id INT NOT NULL REFERENCES orders(order_id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES menu_items(item_id) ON DELETE RESTRICT,
    quantity INT NOT NULL CHECK (quantity > 0)
);

INSERT INTO customers (full_name, phone, bonus_points) VALUES
('Анна Смирнова', '+79130001122', 120),
('Дмитрий Волков', '+79130002233', 45),
('Елена Орлова', '+79130003344', 200),
('Артём Морозов', '+79130004455', 0);

INSERT INTO baristas (full_name, shift_role) VALUES
('София Ким', 'Старший бариста'),
('Максим Громов', 'Бариста');

INSERT INTO menu_items (title, category, price) VALUES
('Капучино', 'Кофе', 220.00),
('Латте', 'Кофе', 240.00),
('Эспрессо', 'Кофе', 150.00),
('Матча латте', 'Чай и матча', 270.00),
('Круассан миндальный', 'Выпечка', 190.00);

INSERT INTO orders (customer_id, barista_id, status) VALUES
(1, 1, 'paid'),
(2, 1, 'paid'),
(3, 2, 'paid'),
(1, 2, 'cancelled');

INSERT INTO order_items (order_id, item_id, quantity) VALUES
(1, 1, 2),
(1, 5, 1),
(2, 2, 1),
(3, 4, 2),
(3, 5, 2),
(4, 3, 1);
