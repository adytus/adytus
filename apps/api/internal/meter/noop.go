package meter

import (
	"context"

	"github.com/google/uuid"

	"github.com/reaganiwadha/adytus/apps/api/internal/billing"
)

// NoopLedger satisfies Ledger when BILLING_MODE=disabled. Model output limits,
// tool-result trimming, and token usage measurement remain active without
// reserving or debiting credits.
type NoopLedger struct{}

func (NoopLedger) Reserve(context.Context, uuid.UUID, int64) (uuid.UUID, error) {
	return uuid.New(), nil
}

func (NoopLedger) Settle(context.Context, uuid.UUID, uuid.UUID, billing.Usage) error {
	return nil
}

func (NoopLedger) Release(context.Context, uuid.UUID) error {
	return nil
}
