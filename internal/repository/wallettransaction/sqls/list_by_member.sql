SELECT t.id, t.member_id, fm.family_id, t.type, t.status, t.amount, t.season_id, t.product_id,
       t.product_title, t.product_description, t.product_category, t.product_price, t.processed_by,
       t.processing_at, t.completed_at, t.cancelled_at, t.created_at
FROM wallet_transactions t JOIN family_members fm ON fm.id=t.member_id
WHERE t.member_id=$1 ORDER BY t.created_at DESC
