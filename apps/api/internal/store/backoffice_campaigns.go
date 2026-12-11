package store

import (
	"context"
	"encoding/json"
)

func BackofficeEbookCampaign(ctx context.Context, q DBTX, download string, offset int) (json.RawMessage, error) {
	var result json.RawMessage
	err := q.QueryRow(ctx, `
		WITH summary AS (
			SELECT count(*) AS signups,
				count(*) FILTER (WHERE download_count > 0) AS downloaders,
				COALESCE(sum(download_count), 0) AS downloads
			FROM ebook_leads
		), page AS (
			SELECT id, email, first_name, industry, team_size, concern, language, country, utm_source, utm_campaign,
				signed_up_at, consent_at IS NOT NULL AND unsubscribed_at IS NULL AS opted_in,
				download_count, last_downloaded_at
			FROM ebook_leads
			WHERE $1 = '' OR ($1 = 'downloaded' AND download_count > 0)
				OR ($1 = 'unrecorded' AND download_count = 0)
			ORDER BY signed_up_at DESC, id DESC
			LIMIT $2 OFFSET $3
		)
		SELECT json_build_object(
			'signups', signups, 'downloaders', downloaders, 'downloads', downloads,
			'total', CASE $1 WHEN 'downloaded' THEN downloaders WHEN 'unrecorded' THEN signups - downloaders ELSE signups END,
			'leads', COALESCE((SELECT json_agg(page ORDER BY signed_up_at DESC, id DESC) FROM page), '[]')
		) FROM summary`, download, BackofficePageSize, offset).Scan(&result)
	return result, err
}
