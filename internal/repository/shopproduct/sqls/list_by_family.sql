SELECT id, family_id, title, description, category, price, active
FROM shop_products WHERE family_id = $1 AND active = TRUE ORDER BY category, title
