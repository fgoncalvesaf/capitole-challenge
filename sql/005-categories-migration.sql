-- Insert 3 initial categories
INSERT INTO product_categories (code, name) VALUES
('CAT001', 'Clothing'),
('CAT002', 'Shoes'),
('CAT003', 'Accessories');

-- Update products table to include category id
ALTER TABLE products ADD COLUMN category_id INTEGER REFERENCES product_categories(id);

-- Update existing products to assign them to categories
-- Clothing: PROD001, PROD004, PROD007
UPDATE products 
SET category_id = 
(SELECT id FROM product_categories WHERE code = 'CAT001')
WHERE code IN ('PROD001', 'PROD004', 'PROD007');

-- Shoes: PROD002, PROD006
UPDATE products 
SET category_id = 
(SELECT id FROM product_categories WHERE code = 'CAT002')
WHERE code IN ('PROD002', 'PROD006');

-- Accessories: PROD003, PROD005, PROD008
UPDATE products 
SET category_id = 
(SELECT id FROM product_categories WHERE code = 'CAT003')
WHERE code IN ('PROD003', 'PROD005', 'PROD008');
