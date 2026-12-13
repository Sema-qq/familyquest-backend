SELECT
    fm.id,
    fm.family_id,
    fm.user_id,
    fm.role,
    fm.balance,
    fm.reserved_balance
FROM family_members fm
WHERE fm.user_id = $1
