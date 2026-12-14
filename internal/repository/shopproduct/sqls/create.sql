INSERT INTO shop_products (id, family_id, title, description, category, price)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, family_id, title, description, category, price, active
