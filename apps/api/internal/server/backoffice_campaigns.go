package server

import (
	"github.com/gofiber/fiber/v3"

	"github.com/reaganiwadha/adytus/apps/api/internal/errs"
	"github.com/reaganiwadha/adytus/apps/api/internal/store"
)

func (s *Server) backofficeEbookCampaign(c fiber.Ctx) error {
	offset, err := backofficeOffset(c)
	if err != nil {
		return err
	}
	download := c.Query("download")
	switch download {
	case "", "downloaded", "unrecorded":
	default:
		return errs.Validation.New("invalid download filter")
	}
	data, err := store.BackofficeEbookCampaign(c.Context(), s.Store.DB, download, offset)
	if err != nil {
		return err
	}
	return c.JSON(data)
}
