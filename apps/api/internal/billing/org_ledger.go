package billing

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/reaganiwadha/adytus/apps/api/internal/errs"
)

// OrgLedger manages per-organization prepaid wallets and optional UTC daily
// caps independently of personal user balances.
type OrgLedger struct {
	DB      *pgxpool.Pool
	HoldTTL time.Duration
}

type OrgEntry struct {
	ID               int64      `json:"id"`
	OrgID            uuid.UUID  `json:"org_id"`
	ActorUserID      *uuid.UUID `json:"actor_user_id,omitempty"`
	DeltaMicros      int64      `json:"delta_micros"`
	DeltaTokens      int64      `json:"delta_tokens"`
	Reason           string     `json:"reason"`
	Model            *string    `json:"model,omitempty"`
	PromptTokens     *int       `json:"prompt_tokens,omitempty"`
	CompletionTokens *int       `json:"completion_tokens,omitempty"`
	Note             *string    `json:"note,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

func (l *OrgLedger) Balance(ctx context.Context, orgID uuid.UUID) (Balance, error) {
	return l.balance(ctx, l.DB, orgID)
}

func (l *OrgLedger) balance(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, orgID uuid.UUID) (Balance, error) {
	var b Balance
	var dailyCap *int64
	err := q.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT SUM(delta_micros) FROM org_credit_ledger WHERE org_id = $1), 0)::bigint,
			COALESCE((SELECT SUM(amount_micros) FROM org_credit_holds WHERE org_id = $1 AND expires_at > now()), 0)::bigint,
			COALESCE((SELECT -SUM(delta_micros) FROM org_credit_ledger
				WHERE org_id = $1 AND reason = 'usage'
				  AND created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'), 0)::bigint,
			COALESCE((SELECT SUM(delta_micros) FROM org_credit_ledger WHERE org_id = $1 AND delta_micros > 0), 0)::bigint,
			COALESCE((SELECT -SUM(delta_micros) FROM org_credit_ledger WHERE org_id = $1 AND delta_micros < 0), 0)::bigint,
			(SELECT daily_cap_micros FROM organizations WHERE id = $1)
	`, orgID).Scan(&b.CreditMicros, &b.HeldMicros, &b.SpentTodayMicros, &b.PurchasedMicros, &b.UsedMicros, &dailyCap)
	if err != nil {
		return Balance{}, err
	}
	if dailyCap != nil {
		b.DailyCapMicros = *dailyCap
	}
	b.AvailableMicros = b.CreditMicros - b.HeldMicros
	b.CreditTokens = Tokens(b.CreditMicros)
	b.HeldTokens = Tokens(b.HeldMicros)
	b.AvailableTokens = Tokens(b.AvailableMicros)
	b.SpentTodayTokens = Tokens(b.SpentTodayMicros)
	b.DailyCapTokens = Tokens(b.DailyCapMicros)
	b.PurchasedTokens = Tokens(b.PurchasedMicros)
	b.UsedTokens = Tokens(b.UsedMicros)
	return b, nil
}

func (l *OrgLedger) Fund(ctx context.Context, orgID, actorID uuid.UUID, amountMicros int64, note string) (Balance, error) {
	if amountMicros <= 0 || amountMicros > MaxAdjustMicros {
		return Balance{}, errs.Validation.New("funding amount out of range")
	}
	var out Balance
	err := pgx.BeginFunc(ctx, l.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO org_credit_ledger (org_id, actor_user_id, delta_micros, reason, note)
			VALUES ($1, $2, $3, 'funding', $4)`, orgID, actorID, amountMicros, note)
		if err != nil {
			return err
		}
		out, err = l.balance(ctx, tx, orgID)
		return err
	})
	return out, err
}

func (l *OrgLedger) History(ctx context.Context, orgID uuid.UUID, limit int) ([]OrgEntry, error) {
	rows, err := l.DB.Query(ctx, `
		SELECT id, org_id, actor_user_id, delta_micros, reason, model, prompt_tokens, completion_tokens, note, created_at
		FROM org_credit_ledger WHERE org_id = $1 ORDER BY id DESC LIMIT $2`, orgID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OrgEntry{}
	for rows.Next() {
		var e OrgEntry
		if err := rows.Scan(&e.ID, &e.OrgID, &e.ActorUserID, &e.DeltaMicros, &e.Reason,
			&e.Model, &e.PromptTokens, &e.CompletionTokens, &e.Note, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.DeltaTokens = Tokens(e.DeltaMicros)
		out = append(out, e)
	}
	return out, rows.Err()
}

// OrgMeterLedger adapts OrgLedger to meter.Ledger for a specific org chat call.
type OrgMeterLedger struct {
	OrgLedger *OrgLedger
	OrgID     uuid.UUID
	ActorID   uuid.UUID
	ChatID    uuid.UUID
}

func (m OrgMeterLedger) Reserve(ctx context.Context, _ uuid.UUID, amountMicros int64) (uuid.UUID, error) {
	amountMicros = max(RoundMicros(amountMicros), MicrosPerToken)
	var holdID uuid.UUID
	err := pgx.BeginFunc(ctx, m.OrgLedger.DB, func(tx pgx.Tx) error {
		var exists int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, m.OrgID).Scan(&exists); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM org_credit_holds WHERE org_id = $1 AND expires_at <= now()`, m.OrgID); err != nil {
			return err
		}
		b, err := m.OrgLedger.balance(ctx, tx, m.OrgID)
		if err != nil {
			return err
		}
		if b.AvailableMicros < amountMicros {
			return errs.BudgetExceeded.New("organization has insufficient credits")
		}
		if b.DailyCapMicros > 0 && b.SpentTodayMicros+b.HeldMicros+amountMicros > b.DailyCapMicros {
			return errs.BudgetExceeded.New("organization daily spending cap reached")
		}
		holdID = uuid.New()
		ttl := m.OrgLedger.HoldTTL
		if ttl <= 0 {
			ttl = 10 * time.Minute
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO org_credit_holds (id, org_id, actor_user_id, amount_micros, expires_at)
			VALUES ($1, $2, $3, $4, $5)`, holdID, m.OrgID, m.ActorID, amountMicros, time.Now().Add(ttl))
		return err
	})
	return holdID, err
}

func (m OrgMeterLedger) Settle(ctx context.Context, _ uuid.UUID, holdID uuid.UUID, u Usage) error {
	charge := RoundMicros(u.CostMicros)
	return pgx.BeginFunc(ctx, m.OrgLedger.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM org_credit_holds WHERE id = $1`, holdID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO org_credit_ledger (org_id, actor_user_id, chat_id, delta_micros, reason, model, prompt_tokens, completion_tokens)
			VALUES ($1, $2, $3, $4, 'usage', $5, $6, $7)`,
			m.OrgID, m.ActorID, m.ChatID, -charge, u.Model, u.PromptTokens, u.CompletionTokens)
		return err
	})
}

func (m OrgMeterLedger) Release(ctx context.Context, holdID uuid.UUID) error {
	_, err := m.OrgLedger.DB.Exec(ctx, `DELETE FROM org_credit_holds WHERE id = $1`, holdID)
	return err
}
