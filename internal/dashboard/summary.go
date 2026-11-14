package dashboard

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Summary struct {
	BalanceExact           string `json:"balance_exact"`
	PaymentCount           int64  `json:"payment_count"`
	ActiveCount            int64  `json:"active_count"`
	SuccessCount           int64  `json:"success_count"`
	SuccessAmountExact     string `json:"success_amount_exact"`
	SuccessTotalExact      string `json:"success_total_exact"`
	ProblemConnectionCount int64  `json:"problem_connection_count"`
	ActiveMerchantCount    int64  `json:"active_merchant_count"`
}

// Read aggregates all customer payments, not the bounded dashboard preview.
// One statement gives the balance and aggregates a shared MVCC snapshot. Money
// uses PostgreSQL numeric SUM and decimal strings (no int64/JavaScript overflow).
// Connections are counted independently of Merchants, including archived ones;
// untested is not itself a failure, but a token rotation cannot close an incident.
// This read never contacts a provider or schedules provider work.
func Read(ctx context.Context, pool *pgxpool.Pool, userID string) (Summary, error) {
	var summary Summary
	err := pool.QueryRow(ctx, `SELECT
		COALESCE((SELECT balance::text FROM credit_accounts WHERE user_id=$1),'0'),
		count(*), count(*) FILTER (WHERE status IN ('pending','verifying')),
		count(*) FILTER (WHERE status='success'),
		COALESCE(sum(amount) FILTER (WHERE status='success'),0)::text,
		COALESCE(sum(total) FILTER (WHERE status='success'),0)::text,
		(SELECT count(*) FROM provider_connections c WHERE c.user_id=$1 AND c.owner_kind='user'
		 AND (c.status IN ('temporary_failure','credentials_rejected') OR EXISTS
		 (SELECT 1 FROM provider_credential_incidents i WHERE i.connection_id=c.id AND i.user_id=$1 AND i.recovered_at IS NULL))),
		(SELECT count(*) FROM merchants WHERE user_id=$1 AND owner_kind='user' AND archived_at IS NULL)
		FROM payments WHERE user_id=$1 AND kind='payment'`, userID).Scan(
		&summary.BalanceExact, &summary.PaymentCount, &summary.ActiveCount, &summary.SuccessCount,
		&summary.SuccessAmountExact, &summary.SuccessTotalExact, &summary.ProblemConnectionCount, &summary.ActiveMerchantCount,
	)
	return summary, err
}
