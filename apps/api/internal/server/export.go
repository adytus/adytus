package server

import (
	"archive/zip"
	"bytes"
	"fmt"
	"mime"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// exportChat is GET /api/chats/:id/export. It returns a private, uncached ZIP
// archive containing transcript.md plus all accessible attachments and
// tool-generated outputs referenced by the chat.
func (s *Server) exportChat(c fiber.Ctx) error {
	o, meta, err := s.loadChat(c)
	if err != nil {
		return err
	}
	a := mustAuth(c)
	msgs, err := s.loadMessages(c.Context(), a, o.ID)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	// Deduplicate referenced files across attachments and tool outputs,
	// preserving first-seen order and generating collision-free archive names.
	type archivedFile struct {
		zipPath     string
		name        string
		unavailable bool
	}
	seen := map[uuid.UUID]archivedFile{}
	usedNames := map[string]int{}

	addFile := func(id uuid.UUID, fallbackName string) archivedFile {
		if existing, ok := seen[id]; ok {
			return existing
		}
		fmeta, data, err := s.readFile(c.Context(), a, id)
		if err != nil {
			res := archivedFile{name: fallbackName, unavailable: true}
			seen[id] = res
			return res
		}
		name := sanitizeExportName(fmeta.Name)
		if name == "" {
			name = sanitizeExportName(fallbackName)
		}
		if name == "" {
			name = id.String()
		}
		unique := uniqueZipName(name, usedNames)
		zp := path.Join("files", unique)
		if w, err := zw.Create(zp); err == nil {
			_, _ = w.Write(data)
		}
		res := archivedFile{zipPath: zp, name: fmeta.Name}
		seen[id] = res
		return res
	}

	var md strings.Builder
	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = "Untitled chat"
	}
	fmt.Fprintf(&md, "# %s\n\n", title)
	fmt.Fprintf(&md, "- **Chat ID:** `%s`\n", o.ID)
	fmt.Fprintf(&md, "- **Model:** `%s`\n", meta.Model)
	fmt.Fprintf(&md, "- **Exported:** %s\n\n---\n\n", time.Now().UTC().Format(time.RFC3339))

	for _, m := range msgs {
		who := "User"
		if m.Role == "assistant" {
			who = "Assistant"
			if m.Model != "" {
				who += " (" + m.Model + ")"
			}
		}
		fmt.Fprintf(&md, "## %s — %s\n\n", who, m.CreatedAt.UTC().Format("2006-01-02 15:04:05 UTC"))

		if len(m.Attachments) > 0 {
			md.WriteString("**Attachments:**\n")
			for _, att := range m.Attachments {
				af := addFile(att.ID, att.Name)
				if af.unavailable {
					fmt.Fprintf(&md, "- %s *(file unavailable)*\n", att.Name)
				} else {
					fmt.Fprintf(&md, "- [%s](%s)\n", af.name, af.zipPath)
				}
			}
			md.WriteString("\n")
		}

		if strings.TrimSpace(m.Content) != "" {
			md.WriteString(m.Content)
			md.WriteString("\n\n")
		}

		var genFiles []archivedFile
		for _, step := range m.Steps {
			for _, f := range step.Files {
				fid, err := uuid.Parse(f.ID)
				if err != nil {
					genFiles = append(genFiles, archivedFile{name: f.Name, unavailable: true})
					continue
				}
				genFiles = append(genFiles, addFile(fid, f.Name))
			}
		}
		if len(genFiles) > 0 {
			md.WriteString("**Generated files:**\n")
			for _, gf := range genFiles {
				if gf.unavailable {
					fmt.Fprintf(&md, "- %s *(file unavailable)*\n", gf.name)
				} else {
					fmt.Fprintf(&md, "- [%s](%s)\n", gf.name, gf.zipPath)
				}
			}
			md.WriteString("\n")
		}

		md.WriteString("---\n\n")
	}

	tw, err := zw.Create("transcript.md")
	if err != nil {
		return err
	}
	if _, err := tw.Write([]byte(md.String())); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}

	slug := slugifyFilename(title)
	if slug == "" {
		slug = "adytus-chat"
	}
	c.Set("Content-Type", "application/zip")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": slug + ".zip"}))
	c.Set("Cache-Control", "private, no-store")
	return c.Send(buf.Bytes())
}

func sanitizeExportName(name string) string {
	base := filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	if base == "." || base == "/" || base == ".." {
		return ""
	}
	return base
}

func uniqueZipName(name string, used map[string]int) string {
	key := strings.ToLower(name)
	n := used[key]
	used[key] = n + 1
	if n == 0 {
		return name
	}
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	return fmt.Sprintf("%s-%d%s", stem, n+1, ext)
}

func slugifyFilename(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(s) {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 48 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}
