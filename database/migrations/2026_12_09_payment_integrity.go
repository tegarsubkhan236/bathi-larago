package migrations

import (
	"context"

	"go.laravel.com/db"
)

func indexPaymentOrderIdentity(ctx context.Context) error {
	_, err := db.Exec(ctx, "ALTER TABLE tr_payments ADD UNIQUE KEY uq_payment_order_identity (order_id,id)")
	return err
}

func enforceRefundPaymentOrder(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE tr_refunds ADD CONSTRAINT fk_refund_payment_order
        FOREIGN KEY (order_id,payment_id) REFERENCES tr_payments(order_id,id)`)
	return err
}
