package server

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/reaganiwadha/adytus/apps/api/internal/errs"
	"github.com/reaganiwadha/adytus/apps/api/internal/store"
)

type backofficeWindow struct {
	start, end time.Time
	offset     int
}

func parseBackofficeWindow(c fiber.Ctx, allowSnapshot bool) (backofficeWindow, error) {
	days, _ := strconv.Atoi(c.Query("days", "30"))
	if days != 7 && days != 30 && days != 90 {
		return backofficeWindow{}, errs.Validation.New("days must be 7, 30 or 90")
	}
	offset, err := backofficeOffset(c)
	if err != nil {
		return backofficeWindow{}, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	end := now
	if snapshot := c.Query("as_of"); snapshot != "" {
		end, err = time.Parse(time.RFC3339Nano, snapshot)
		if !allowSnapshot || err != nil || end.After(now) {
			return backofficeWindow{}, errs.Validation.New("invalid as_of")
		}
		end = end.UTC().Truncate(time.Microsecond)
	}
	return backofficeWindow{end.AddDate(0, 0, -days), end, offset}, nil
}

func backofficeOffset(c fiber.Ctx) (int, error) {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 || page > 1_000_000 {
		return 0, errs.Validation.New("invalid page")
	}
	return (page - 1) * store.BackofficePageSize, nil
}

func (s *Server) backofficeOverview(c fiber.Ctx) error {
	window, err := parseBackofficeWindow(c, false)
	if err != nil {
		return err
	}
	data, err := store.BackofficeOverview(c.Context(), s.Store.DB, window.start, window.end)
	if err != nil {
		return err
	}
	return c.JSON(json.RawMessage(data))
}

func (s *Server) backofficeDirectory(c fiber.Ctx) error {
	window, err := parseBackofficeWindow(c, true)
	if err != nil {
		return err
	}
	filter := store.DirectoryFilter{
		Search: strings.TrimSpace(c.Query("q")), Role: c.Query("role"), Activity: c.Query("activity"),
		Sort: c.Query("sort", "newest"), Offset: window.offset,
	}
	if id, err := uuid.Parse(filter.Search); err == nil {
		filter.ID = uuid.NullUUID{UUID: id, Valid: true}
	}
	if len(filter.Search) > 320 || strings.ContainsRune(filter.Search, 0) ||
		(filter.Role != "" && filter.Role != "admin" && filter.Role != "member") ||
		(filter.Activity != "" && filter.Activity != "active" && filter.Activity != "inactive") {
		return errs.Validation.New("invalid directory filter")
	}
	switch filter.Sort {
	case "newest", "active", "requests", "tokens", "charges":
	default:
		return errs.Validation.New("invalid directory sort")
	}
	data, err := store.BackofficeDirectory(c.Context(), s.Store.DB, window.start, window.end, filter)
	if err != nil {
		return err
	}
	return c.JSON(data)
}

func (s *Server) backofficeUserDetail(c fiber.Ctx) error {
	id, err := userParam(c)
	if err != nil {
		return err
	}
	rows, err := store.BackofficeIdentities(c.Context(), s.Store.DB, id)
	if err != nil {
		return err
	}
	viewer := mustAuth(c).UserID
	for i, u := range rows {
		if u.ID != id {
			continue
		}
		balance, err := s.Ledger.Balance(c.Context(), id)
		if err != nil {
			return err
		}
		rows[i].CreditMicros = balance.CreditMicros
		rows[i].HeldMicros = balance.HeldMicros
		rows[i].SpentTodayMicros = balance.SpentTodayMicros
		rows[i].PurchasedMicros = balance.PurchasedMicros
		rows[i].UsedMicros = balance.UsedMicros
		view := buildSelectedAdminUserViews(rows, viewer, s.Ledger.DailyCapMicros, id)[0]
		return c.JSON(fiber.Map{"user": view, "viewer_id": viewer})
	}
	return errs.NotFound.New("no user with that id")
}

func (s *Server) backofficeUserUsage(c fiber.Ctx) error {
	id, err := userParam(c)
	if err != nil {
		return err
	}
	window, err := parseBackofficeWindow(c, true)
	if err != nil {
		return err
	}
	data, err := store.BackofficeUserUsage(c.Context(), s.Store.DB, id, window.start, window.end, window.offset)
	if errors.Is(err, pgx.ErrNoRows) {
		return errs.NotFound.New("no user with that id")
	}
	if err != nil {
		return err
	}
	return c.JSON(data)
}
