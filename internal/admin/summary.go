package admin

import (
	"context"
	"github.com/jackc/pgx/v5"
)

// Totals are decimal strings: SUM(bigint) is numeric and can exceed both int64
// and the browser's exact number range. Purchases and grants are never revenue.
type Summary struct {
	UserCount              int64  `json:"user_count"`
	PaymentCount           int64  `json:"payment_count"`
	ActivePaymentCount     int64  `json:"active_payment_count"`
	SuccessfulPaymentCount int64  `json:"successful_payment_count"`
	PaymentPrincipal       string `json:"payment_principal_exact"`
	PaymentTotal           string `json:"payment_total_exact"`
	PurchaseCount          int64  `json:"purchase_count"`
	PurchasePrincipal      string `json:"purchase_principal_exact"`
	PurchaseTotal          string `json:"purchase_total_exact"`
	ServiceFees            string `json:"service_fees_exact"`
	Grants                 string `json:"grants_exact"`
	Adjustments            string `json:"adjustments_exact"`
	RegistrationBonus      string `json:"registration_bonus_exact"`
	CreditBalance          string `json:"credit_balance_exact"`
	ProblemConnections     int64  `json:"problem_connection_count"`
	FailedWebhooks         int64  `json:"failed_webhook_count"`
	FailedBatchRecipients  int64  `json:"failed_batch_recipient_count"`
}

func readSummary(ctx context.Context, tx pgx.Tx) (Summary, error) {
	var s Summary
	err := tx.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM users),
		count(*) FILTER (WHERE kind='payment'),
		count(*) FILTER (WHERE kind='payment' AND status IN ('pending','verifying')),
		count(*) FILTER (WHERE kind='payment' AND status='success'),
		coalesce(sum(amount) FILTER (WHERE kind='payment' AND status='success'),0)::text,
		coalesce(sum(total) FILTER (WHERE kind='payment' AND status='success'),0)::text,
		count(*) FILTER (WHERE kind='credit_purchase'),
		coalesce(sum(amount) FILTER (WHERE kind='credit_purchase' AND status='success'),0)::text,
		coalesce(sum(total) FILTER (WHERE kind='credit_purchase' AND status='success'),0)::text,
		(SELECT coalesce(-sum(delta) FILTER (WHERE kind='service_fee'),0)::text FROM credit_ledger),
		(SELECT coalesce(sum(delta) FILTER (WHERE kind='admin_grant'),0)::text FROM credit_ledger),
		(SELECT coalesce(sum(delta) FILTER (WHERE kind='credit_adjustment'),0)::text FROM credit_ledger),
		(SELECT coalesce(sum(delta) FILTER (WHERE kind='registration_bonus'),0)::text FROM credit_ledger),
		(SELECT coalesce(sum(balance),0)::text FROM credit_accounts),
		(SELECT count(*) FROM provider_connections c WHERE status IN ('temporary_failure','credentials_rejected') OR EXISTS(SELECT 1 FROM provider_credential_incidents i WHERE i.connection_id=c.id AND recovered_at IS NULL)),
		(SELECT count(*) FROM webhook_runs WHERE status='failed'),
		(SELECT count(*) FROM admin_credit_batch_recipients WHERE status='failed')
		FROM payments`).Scan(&s.UserCount, &s.PaymentCount, &s.ActivePaymentCount, &s.SuccessfulPaymentCount, &s.PaymentPrincipal, &s.PaymentTotal, &s.PurchaseCount, &s.PurchasePrincipal, &s.PurchaseTotal, &s.ServiceFees, &s.Grants, &s.Adjustments, &s.RegistrationBonus, &s.CreditBalance, &s.ProblemConnections, &s.FailedWebhooks, &s.FailedBatchRecipients)
	return s, err
}
