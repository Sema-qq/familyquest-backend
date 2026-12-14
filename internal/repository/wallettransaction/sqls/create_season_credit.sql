INSERT INTO wallet_transactions (id, member_id, type, status, amount, season_id, completed_at)
VALUES ($1, $2, 'season_credit', 'completed', $4, $3, $5)
