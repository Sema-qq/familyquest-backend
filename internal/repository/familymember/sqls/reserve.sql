UPDATE family_members SET reserved_balance = reserved_balance + $2, updated_at = now()
WHERE id = $1 AND balance - reserved_balance >= $2
