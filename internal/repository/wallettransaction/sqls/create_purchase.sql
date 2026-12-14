WITH inserted AS (
    INSERT INTO wallet_transactions (id, member_id, type, status, amount, product_id, product_title, product_description, product_category, product_price, created_at)
    VALUES ($1, $2, 'purchase', 'pending', -$7, $3, $4, $5, $6, $7, $8)
    RETURNING *
)
SELECT i.id, i.member_id, fm.family_id, i.type, i.status, i.amount, i.season_id, i.product_id,
       i.product_title, i.product_description, i.product_category, i.product_price, i.processed_by,
       i.processing_at, i.completed_at, i.cancelled_at, i.created_at
FROM inserted i JOIN family_members fm ON fm.id=i.member_id
