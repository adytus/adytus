package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PaymentMethod describes a configured payment method exposed to the client.
type PaymentMethod struct {
	ID         string   `json:"id"`
	Label      string   `json:"label"`
	Kind       string   `json:"kind"` // "crypto" or "fiat"
	Currencies []string `json:"currencies"`
	Enabled    bool     `json:"enabled"`
}

// PaymentAdapter is implemented by each payment backend (Base, NEAR, or future
// fiat adapters such as QRIS).
type PaymentAdapter interface {
	ID() string
	Method(ctx context.Context) PaymentMethod
}

// PaymentEvent is a confirmed payment delivered by any adapter (on-chain
// watcher, webhook, or invoice poll) to be credited once into the ledger.
type PaymentEvent struct {
	UserID      uuid.UUID
	Adapter     string
	ExternalID  string
	IntentID    *uuid.UUID
	Currency    string
	AmountMinor int64
	PaidMicros  int64
	Metadata    map[string]any
	OccurredAt  time.Time
}

// PaymentRegistry coordinates registered payment adapters and provides a single
// atomic, idempotent settlement path into credit_ledger.
type PaymentRegistry struct {
	DB       *pgxpool.Pool
	Ledger   *Ledger
	Vouchers *Vouchers
	adapters []PaymentAdapter
}

func NewPaymentRegistry(db *pgxpool.Pool, ledger *Ledger, vouchers *Vouchers) *PaymentRegistry {
	return &PaymentRegistry{DB: db, Ledger: ledger, Vouchers: vouchers}
}

func (r *PaymentRegistry) Register(a PaymentAdapter) {
	if a != nil {
		r.adapters = append(r.adapters, a)
	}
}

func (r *PaymentRegistry) Methods(ctx context.Context) []PaymentMethod {
	out := make([]PaymentMethod, 0, len(r.adapters))
	for _, a := range r.adapters {
		out = append(out, a.Method(ctx))
	}
	return out
}

func (r *PaymentRegistry) EnabledIDs(ctx context.Context) []string {
	out := []string{}
	for _, a := range r.adapters {
		if m := a.Method(ctx); m.Enabled {
			out = append(out, m.ID)
		}
	}
	return out
}

// SettleEvent records a confirmed adapter payment and credits the user's ledger
// atomically. Duplicate (adapter, external_id) events are ignored idempotently.
func (r *PaymentRegistry) SettleEvent(ctx context.Context, ev PaymentEvent) (credited bool, err error) {
	if ev.Adapter == "" || ev.ExternalID == "" || ev.PaidMicros <= 0 || ev.AmountMinor <= 0 {
		return false, fmt.Errorf("invalid payment event")
	}
	metaJSON, err := json.Marshal(ev.Metadata)
	if err != nil || len(metaJSON) == 0 {
		metaJSON = []byte("{}")
	}

	err = pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		v, err := discountFor(ctx, tx, ev.UserID)
		if err != nil {
			return err
		}
		creditMicros := v.credit(ev.PaidMicros)
		bonusMicros := creditMicros - ev.PaidMicros

		tag, err := tx.Exec(ctx, `
			INSERT INTO payment_events
				(user_id, adapter, external_id, intent_id, currency, amount_minor, paid_micros, credit_micros, voucher_id, bonus_micros, status, metadata)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'credited', $11)
			ON CONFLICT (adapter, external_id) DO NOTHING`,
			ev.UserID, ev.Adapter, ev.ExternalID, ev.IntentID, ev.Currency,
			ev.AmountMinor, ev.PaidMicros, creditMicros, v.id, bonusMicros, metaJSON)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if ev.IntentID != nil {
			_, err = tx.Exec(ctx, `UPDATE payment_intents SET status = 'settled', updated_at = now() WHERE id = $1`, *ev.IntentID)
			if err != nil {
				return err
			}
		}
		plan := Plan{ID: ev.Adapter, PriceMicros: ev.PaidMicros, CreditMicros: creditMicros}
		ref := ev.Adapter + ":" + ev.ExternalID
		if err := r.Ledger.SubscribeTx(ctx, tx, ev.UserID, plan, ref); err != nil {
			return err
		}
		credited = true
		return nil
	})
	return credited, err
}

// BaseAdapter exposes the existing Base USDC/ETH watcher through PaymentAdapter.
type BaseAdapter struct{ Deposits *Deposits }

func (BaseAdapter) ID() string { return "base" }

func (a BaseAdapter) Method(context.Context) PaymentMethod {
	return PaymentMethod{
		ID:         "base",
		Label:      "Base (USDC / ETH)",
		Kind:       "crypto",
		Currencies: []string{"USDC", "ETH"},
		Enabled:    a.Deposits != nil,
	}
}

// NearAdapter exposes the existing NEAR / NEAR USDC watcher through PaymentAdapter.
type NearAdapter struct{ Near *Near }

func (NearAdapter) ID() string { return "near" }

func (a NearAdapter) Method(ctx context.Context) PaymentMethod {
	return PaymentMethod{
		ID:         "near",
		Label:      "NEAR (NEAR / USDC)",
		Kind:       "crypto",
		Currencies: []string{"NEAR", "USDC"},
		Enabled:    a.Near != nil && a.Near.Enabled(ctx),
	}
}
