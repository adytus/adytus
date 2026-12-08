package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Each ledger row represents one settlement. ID is only used internally
// with wallet to break ties, since the ledgers have independent sequences.
const usageRows = `
	SELECT id, user_id AS actor, created_at, NULLIF(model, '') AS model, 'personal' AS wallet,
		COALESCE(prompt_tokens, 0) AS input_tokens, COALESCE(completion_tokens, 0) AS output_tokens,
		-delta_micros AS charge_micros
	FROM credit_ledger
	WHERE reason = 'usage' AND created_at >= $1 AND created_at < $2
		AND ($3::uuid IS NULL OR user_id = $3)
	UNION ALL
	SELECT id, actor_user_id, created_at, NULLIF(model, ''), 'organization',
		COALESCE(prompt_tokens, 0), COALESCE(completion_tokens, 0), -delta_micros
	FROM org_credit_ledger
	WHERE reason = 'usage' AND created_at >= $1 AND created_at < $2
		AND ($3::uuid IS NULL OR actor_user_id = $3)
`

const usageTotals = `
	COUNT(*) AS requests,
	COALESCE(SUM(input_tokens), 0) AS input_tokens,
	COALESCE(SUM(output_tokens), 0) AS output_tokens,
	COALESCE(SUM(charge_micros), 0) AS charge_micros
`

const usageSeries = `
	daily AS (
		SELECT (created_at AT TIME ZONE 'UTC')::date AS day, ` + usageTotals + `
		FROM period GROUP BY 1
	),
	models AS (
		SELECT model, ` + usageTotals + `
		FROM period GROUP BY model ORDER BY requests DESC, model NULLS LAST
	),
	series AS (
		SELECT days.day::date AS day, COALESCE(d.requests, 0) AS requests,
			COALESCE(d.input_tokens, 0) AS input_tokens, COALESCE(d.output_tokens, 0) AS output_tokens,
			COALESCE(d.charge_micros, 0) AS charge_micros,
			days.day < ($4::timestamptz AT TIME ZONE 'UTC')
				OR days.day + interval '1 day' > ($2::timestamptz AT TIME ZONE 'UTC') AS partial
		FROM generate_series(
			date_trunc('day', $4::timestamptz AT TIME ZONE 'UTC'),
			$2::timestamptz AT TIME ZONE 'UTC', interval '1 day'
		) AS days(day) LEFT JOIN daily d ON d.day = days.day::date
		WHERE days.day < ($2::timestamptz AT TIME ZONE 'UTC')
	)
`

func BackofficeOverview(ctx context.Context, q DBTX, start, end time.Time) (json.RawMessage, error) {
	var out json.RawMessage
	current := end.AddDate(0, 0, -30)
	lower := current.AddDate(0, 0, -30)
	if start.Before(lower) {
		lower = start
	}
	err := q.QueryRow(ctx, `
		WITH usage AS (`+usageRows+`),
		period AS (SELECT * FROM usage WHERE created_at >= $4),
		`+usageSeries+`,
		headline AS (SELECT COUNT(DISTINCT actor) AS mau, `+usageTotals+` FROM usage WHERE created_at >= $5),
		top_users AS (
			SELECT u.id, u.email, `+usageTotals+`
			FROM period JOIN users u ON u.id = period.actor GROUP BY u.id
			ORDER BY requests DESC, u.id LIMIT 10
		)
		SELECT json_build_object(
			'as_of', $2::timestamptz, 'start', $4::timestamptz,
			'headline', (SELECT row_to_json(headline) FROM headline),
			'previous_mau', (SELECT COUNT(DISTINCT actor) FROM usage WHERE created_at >= $6 AND created_at < $5),
			'daily', COALESCE((SELECT json_agg(series ORDER BY day) FROM series), '[]'),
			'models', COALESCE((SELECT json_agg(m ORDER BY requests DESC, model NULLS LAST) FROM (SELECT * FROM models ORDER BY requests DESC, model NULLS LAST LIMIT 10) m), '[]'),
			'top_users', COALESCE((SELECT json_agg(top_users ORDER BY requests DESC, id) FROM top_users), '[]'))
	`, lower, end, nil, start, current, current.AddDate(0, 0, -30)).Scan(&out)
	return out, err
}

const BackofficePageSize = 25

type DirectoryFilter struct {
	Search, Role, Activity, Sort string
	ID                           uuid.NullUUID
	Offset                       int
}

func BackofficeDirectory(ctx context.Context, q DBTX, start, end time.Time, f DirectoryFilter) (json.RawMessage, error) {
	order := map[string]string{
		"newest":   "created_at DESC, id",
		"active":   "last_active DESC NULLS LAST, id",
		"requests": "requests DESC, id",
		"tokens":   "input_tokens + output_tokens DESC, id",
		"charges":  "charge_micros DESC, id",
	}[f.Sort]
	if order == "" {
		order = "created_at DESC, id"
	}
	var out json.RawMessage
	err := q.QueryRow(ctx, `
		WITH usage AS (`+usageRows+`), accounts AS (
			SELECT id, email, is_admin, created_at FROM users
			WHERE ($4 = '' OR strpos(lower(email), lower($4)) > 0 OR id = $5)
				AND ($6 = '' OR is_admin = ($6 = 'admin'))
		), totals AS (
			SELECT actor, MAX(usage.created_at) AS last_active, `+usageTotals+`
			FROM usage JOIN accounts ON accounts.id = actor GROUP BY actor
		), matches AS (
			SELECT a.id, a.email, a.is_admin, a.created_at, t.last_active,
				COALESCE(t.requests, 0) AS requests, COALESCE(t.input_tokens, 0) AS input_tokens,
				COALESCE(t.output_tokens, 0) AS output_tokens, COALESCE(t.charge_micros, 0) AS charge_micros
			FROM accounts a LEFT JOIN totals t ON a.id = t.actor
			WHERE $7 = '' OR (t.actor IS NOT NULL) = ($7 = 'active')
		), page AS (
			SELECT * FROM matches ORDER BY `+order+` LIMIT $8 OFFSET $9
		)
		SELECT json_build_object('as_of', $2::timestamptz, 'start', $1::timestamptz,
			'total', (SELECT COUNT(*) FROM matches),
			'users', COALESCE((SELECT json_agg(page ORDER BY `+order+`) FROM page), '[]'))
	`, start, end, nil, f.Search, f.ID, f.Role, f.Activity, BackofficePageSize, f.Offset).Scan(&out)
	return out, err
}

func BackofficeUserUsage(ctx context.Context, q DBTX, id uuid.UUID, start, end time.Time, offset int) (json.RawMessage, error) {
	var out json.RawMessage
	err := q.QueryRow(ctx, `
		WITH period AS (`+usageRows+`), `+usageSeries+`,
		totals AS (SELECT `+usageTotals+` FROM period),
		recent AS (
			SELECT id, created_at, model, wallet, input_tokens, output_tokens, charge_micros
			FROM period ORDER BY created_at DESC, wallet, id DESC LIMIT $5 OFFSET $6
		)
		SELECT json_build_object(
			'as_of', $2::timestamptz, 'start', $4::timestamptz,
			'totals', (SELECT row_to_json(totals) FROM totals),
			'daily', COALESCE((SELECT json_agg(series ORDER BY day) FROM series), '[]'),
			'models', COALESCE((SELECT json_agg(models ORDER BY requests DESC, model NULLS LAST) FROM models), '[]'),
			'recent', COALESCE((SELECT jsonb_agg(to_jsonb(recent) - 'id' ORDER BY created_at DESC, wallet, id DESC) FROM recent), '[]'))
		FROM users WHERE id = $3
	`, start, end, id, start, BackofficePageSize, offset).Scan(&out)
	return out, err
}

func BackofficeIdentities(ctx context.Context, q DBTX, target uuid.UUID) ([]AdminUser, error) {
	rows, err := q.Query(ctx, `
		SELECT id, email, is_admin, admin_granted_by, admin_granted_at, created_at, daily_cap_micros
		FROM users WHERE is_admin OR id = $1`, target)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []AdminUser
	for rows.Next() {
		var u AdminUser
		if err := rows.Scan(&u.ID, &u.Email, &u.IsAdmin, &u.AdminGrantedBy, &u.AdminGrantedAt, &u.CreatedAt, &u.DailyCapMicros); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}
