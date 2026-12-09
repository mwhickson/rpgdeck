package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mwhickson/rpgdeck/internal/repo"
)

// encounterMarker separates the player-safe part of a log summary from the
// hidden encounter text the backend appends for solo/GM use.
const encounterMarker = "; encounter:"

// MarkdownExport reports where a saved export landed and returns its content.
type MarkdownExport struct {
	Path     string `json:"path"`
	Markdown string `json:"markdown"`
}

// SetExportDir configures the directory SaveMarkdownExport writes into.
func (s *Service) SetExportDir(dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.exportDir = strings.TrimSpace(dir)
}

// ExportMarkdown renders the full solo session log as deterministic Markdown.
// Structured details are included for the solo/GM record.
func (s *Service) ExportMarkdown() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	markdown, _, err := s.exportMarkdown(false)
	return markdown, err
}

// ExportPlayerMarkdown renders a player-safe export. It keeps summaries but
// strips hidden encounter text and omits structured GM-only details.
func (s *Service) ExportPlayerMarkdown() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	markdown, _, err := s.exportMarkdown(true)
	return markdown, err
}

// SaveMarkdownExport writes the full solo export to the configured export
// directory and returns the path plus the rendered Markdown.
func (s *Service) SaveMarkdownExport() (MarkdownExport, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	markdown, campaign, err := s.exportMarkdown(false)
	if err != nil {
		return MarkdownExport{}, err
	}
	if s.exportDir == "" {
		return MarkdownExport{}, errors.New("export directory is not configured")
	}
	if err := os.MkdirAll(s.exportDir, 0o755); err != nil {
		return MarkdownExport{}, fmt.Errorf("create export directory: %w", err)
	}

	name := fmt.Sprintf("session_%s_%s.md",
		sanitizeFilename(campaign.ID), time.Now().Format("20060102-150405"))
	path := filepath.Join(s.exportDir, name)
	if err := os.WriteFile(path, []byte(markdown), 0o644); err != nil {
		return MarkdownExport{}, fmt.Errorf("write export: %w", err)
	}
	return MarkdownExport{Path: path, Markdown: markdown}, nil
}

func (s *Service) exportMarkdown(playerSafe bool) (string, repo.Campaign, error) {
	ctx := context.Background()
	rp := repo.New(s.db)
	campaign, err := currentCampaign(ctx, rp)
	if err != nil {
		return "", repo.Campaign{}, err
	}
	entries, err := rp.ListLog(ctx, campaign.ID, 0)
	if err != nil {
		return "", repo.Campaign{}, err
	}

	info := s.Info()
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", escapeInline(campaign.Name))
	fmt.Fprintf(&b, "- Campaign ID: `%s`\n", campaign.ID)
	fmt.Fprintf(&b, "- Cartridge: %s (`%s`) v%s\n", escapeInline(info.Name), info.ID, info.Version)
	fmt.Fprintf(&b, "- Cartridge hash: `%s`\n", info.Hash)
	fmt.Fprintf(&b, "- World: day %d, watch %d of %d\n", campaign.WorldDay, campaign.WorldWatch, watchesPerDay)
	b.WriteString("\n## Session Log\n")

	if len(entries) == 0 {
		b.WriteString("\n_No entries recorded._\n")
		return b.String(), campaign, nil
	}

	for _, entry := range entries {
		fmt.Fprintf(&b, "\n### %s - %s\n\n", strings.TrimSpace(entry.Timestamp), entryLabel(entry.EntryType))
		fmt.Fprintf(&b, "%s\n", escapeInline(visibleSummary(entry.Summary)))
		if playerSafe {
			continue
		}
		if details := renderDetails(entry); details != "" {
			b.WriteString("\n")
			b.WriteString(strings.TrimRight(details, "\n"))
			b.WriteString("\n")
		}
	}

	return b.String(), campaign, nil
}

func sanitizeFilename(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "campaign"
	}
	return out
}

func entryLabel(entryType string) string {
	switch entryType {
	case repo.EntryTypeMove:
		return "Move"
	case repo.EntryTypeRoll:
		return "Roll"
	case repo.EntryTypeOracle:
		return "Oracle"
	case repo.EntryTypeClock:
		return "Clock"
	case repo.EntryTypeNote:
		return "Note"
	default:
		trimmed := strings.TrimSpace(entryType)
		if trimmed == "" {
			return "Note"
		}
		return strings.ToUpper(trimmed[:1]) + trimmed[1:]
	}
}

func renderDetails(entry repo.SessionLog) string {
	raw := strings.TrimSpace(entry.DetailsJSON)
	if raw == "" || raw == "{}" {
		return ""
	}

	if jsonHasKey(raw, "notes") {
		var details hexNoteDetails
		if err := json.Unmarshal([]byte(raw), &details); err == nil {
			return renderHexNote(details)
		}
	}
	if jsonHasKey(raw, "clockId") {
		var details clockAdjustDetails
		if err := json.Unmarshal([]byte(raw), &details); err == nil {
			return renderClockAdjust(details)
		}
	}
	if jsonHasKey(raw, "rumourId") {
		var details rumourResolveDetails
		if err := json.Unmarshal([]byte(raw), &details); err == nil {
			return renderRumourResolve(details)
		}
	}

	switch entry.EntryType {
	case repo.EntryTypeMove:
		var details moveDetails
		if err := json.Unmarshal([]byte(raw), &details); err == nil {
			return renderMoveDetails(details)
		}
	case repo.EntryTypeNote:
		var check EncounterCheck
		if err := json.Unmarshal([]byte(raw), &check); err == nil && check.Chance != "" {
			return renderEncounterCheck(check)
		}
		var hex hexActionDetails
		if err := json.Unmarshal([]byte(raw), &hex); err == nil && (hex.Terrain != "" || hex.Landmark != "") {
			return renderHexAction(hex)
		}
	}

	return fmt.Sprintf("```json\n%s\n```", raw)
}

func jsonHasKey(raw, key string) bool {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &probe); err != nil {
		return false
	}
	_, ok := probe[key]
	return ok
}

func renderHexNote(details hexNoteDetails) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- Hex: %s\n", hexLabel(details.Q, details.R))
	if strings.TrimSpace(details.Notes) == "" {
		b.WriteString("- Notes cleared\n")
		return b.String()
	}
	b.WriteString("\n")
	b.WriteString(details.Notes)
	b.WriteString("\n")
	return b.String()
}

func renderClockAdjust(details clockAdjustDetails) string {
	return fmt.Sprintf("- Clock: %s [%d/%d] -> [%d/%d]\n",
		details.Name, details.From, details.Max, details.To, details.Max)
}

func renderRumourResolve(details rumourResolveDetails) string {
	return fmt.Sprintf("- Rumour: %s\n- Target: %s\n- Status: resolved\n",
		details.Title, hexLabel(details.TargetQ, details.TargetR))
}

func renderHexAction(details hexActionDetails) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- Hex: %s\n", hexLabel(details.Q, details.R))
	fmt.Fprintf(&b, "- Terrain: %s\n", details.Terrain)
	fmt.Fprintf(&b, "- Landmark: %s\n", details.Landmark)
	if details.Encounter != "" {
		fmt.Fprintf(&b, "- Encounter: %s\n", details.Encounter)
	}
	return b.String()
}

func renderMoveDetails(details moveDetails) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- From: %s\n", hexLabel(details.FromQ, details.FromR))
	fmt.Fprintf(&b, "- To: %s\n", hexLabel(details.ToQ, details.ToR))
	fmt.Fprintf(&b, "- Day %d, watch %d\n", details.Day, details.Watch)
	if details.DayRollover {
		b.WriteString("- Day rolled over\n")
	}
	b.WriteString("\n")
	b.WriteString(renderEncounterCheck(details.Encounter))
	return b.String()
}

func renderEncounterCheck(check EncounterCheck) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- Watch check: %s -> %d (target %d, rolls %s)\n",
		check.Chance, check.Total, check.Target, joinInts(check.Rolls))
	if check.Triggered {
		fmt.Fprintf(&b, "- Encounter: %s\n", check.Encounter)
	} else {
		b.WriteString("- No encounter\n")
	}
	return b.String()
}

func joinInts(values []int) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ", ")
}

// visibleSummary removes the hidden encounter text that the solo log appends
// after the encounterMarker. Encounter text is rendered from structured details
// in the full export and omitted entirely from the player export.
func visibleSummary(summary string) string {
	lower := strings.ToLower(summary)
	if i := strings.Index(lower, encounterMarker); i >= 0 {
		return strings.TrimSpace(summary[:i])
	}
	return summary
}

// escapeInline escapes Markdown control characters so log text renders
// literally instead of being interpreted as formatting or raw HTML.
func escapeInline(text string) string {
	var b strings.Builder
	b.Grow(len(text) + 8)
	for i, r := range text {
		switch r {
		case '\\', '`', '*', '_', '{', '}', '[', ']', '|', '#':
			b.WriteByte('\\')
		case '<':
			// Escape only HTML-ish angle brackets; leave comparisons like <=
			// readable.
			if i+1 < len(text) && isHTMLStart(text[i+1]) {
				b.WriteByte('\\')
			}
		case '>', '-', '+':
			// Escape block markers only when they start the line.
			if i == 0 {
				b.WriteByte('\\')
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isHTMLStart(c byte) bool {
	return c == '/' || c == '!' || c == '?' ||
		(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
