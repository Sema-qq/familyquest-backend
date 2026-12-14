UPDATE family_members SET reserved_balance = reserved_balance - $2, updated_at = now()
WHERE id = $1 AND reserved_balance >= $2
