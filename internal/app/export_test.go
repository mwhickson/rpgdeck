package app

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mwhickson/rpgdeck/internal/repo"
)

var updateGolden = flag.Bool("update", false, "update Markdown export golden files")

func TestExportMarkdownGolden(t *testing.T) {
	svc := exportFixture(t)

	got, err := svc.ExportMarkdown()
	if err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	checkGolden(t, filepath.Join("testdata", "export.golden.md"), got)
}

func TestExportPlayerMarkdownGolden(t *testing.T) {
	svc := exportFixture(t)

	got, err := svc.ExportPlayerMarkdown()
	if err != nil {
		t.Fatalf("ExportPlayerMarkdown: %v", err)
	}
	checkGolden(t, filepath.Join("testdata", "export_player.golden.md"), got)
}

func TestPlayerExportStripsHiddenEncounter(t *testing.T) {
	svc := exportFixture(t)

	full, err := svc.ExportMarkdown()
	if err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	safe, err := svc.ExportPlayerMarkdown()
	if err != nil {
		t.Fatalf("ExportPlayerMarkdown: %v", err)
	}

	for _, secret := range []string{"A grue waits just outside the lamplight", "Hidden GM text"} {
		if !strings.Contains(full, secret) {
			t.Errorf("full export is missing GM-only text %q", secret)
		}
		if strings.Contains(safe, secret) {
			t.Errorf("player export leaked GM-only text %q", secret)
		}
	}
	if strings.Contains(safe, "```json") {
		t.Error("player export included structured GM details")
	}
}

func TestExportIsDeterministic(t *testing.T) {
	svc := exportFixture(t)

	first, err := svc.ExportMarkdown()
	if err != nil {
		t.Fatalf("ExportMarkdown first: %v", err)
	}
	second, err := svc.ExportMarkdown()
	if err != nil {
		t.Fatalf("ExportMarkdown second: %v", err)
	}
	if first != second {
		t.Error("two exports of unchanged state differ")
	}
}

func TestSaveMarkdownExportWritesFile(t *testing.T) {
	svc := exportFixture(t)
	dir := t.TempDir()
	svc.SetExportDir(dir)

	result, err := svc.SaveMarkdownExport()
	if err != nil {
		t.Fatalf("SaveMarkdownExport: %v", err)
	}
	if filepath.Dir(result.Path) != dir {
		t.Errorf("export path %q is not inside %q", result.Path, dir)
	}
	if !strings.HasSuffix(result.Path, ".md") {
		t.Errorf("export path %q does not end in .md", result.Path)
	}

	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	if string(data) != result.Markdown {
		t.Error("saved file does not match the returned Markdown")
	}
	full, err := svc.ExportMarkdown()
	if err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	if result.Markdown != full {
		t.Error("saved export does not match ExportMarkdown output")
	}
}

func TestSaveMarkdownExportRequiresDirectory(t *testing.T) {
	svc := exportFixture(t)

	if _, err := svc.SaveMarkdownExport(); err == nil {
		t.Fatal("SaveMarkdownExport succeeded without a configured directory")
	}
}

func exportFixture(t *testing.T) *Service {
	t.Helper()

	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	ctx := context.Background()
	rp := repo.New(svc.db)
	campaign, err := currentCampaign(ctx, rp)
	if err != nil {
		t.Fatalf("currentCampaign: %v", err)
	}

	entries := []repo.SessionLog{
		{
			EntryType: repo.EntryTypeMove,
			Summary:   "Moved to 04.03 (day 1, watch 2); encounter: A grue waits just outside the lamplight",
			DetailsJSON: mustJSON(t, moveDetails{
				FromQ: 0, FromR: 0, ToQ: 1, ToR: 0,
				Day: 1, Watch: 2,
				Encounter: EncounterCheck{
					Chance:    "1d6<=2",
					Rolls:     []int{1},
					Total:     1,
					Target:    2,
					Triggered: true,
					Encounter: "A grue waits just outside the lamplight",
				},
			}),
		},
		{
			EntryType: repo.EntryTypeNote,
			Summary:   "Watch check 1d6<=2 -> 1; encounter: Hidden GM text",
			DetailsJSON: mustJSON(t, EncounterCheck{
				Chance:    "1d6<=2",
				Rolls:     []int{1},
				Total:     1,
				Target:    2,
				Triggered: true,
				Encounter: "Hidden GM text",
			}),
		},
		{
			EntryType: repo.EntryTypeRoll,
			Summary:   "3d6 -> 12 [4,4,4]",
		},
		{
			EntryType: repo.EntryTypeOracle,
			Summary:   "even [10] vs 9: YES (No, but *twist*)",
		},
		{
			EntryType: repo.EntryTypeClock,
			Summary:   "Warden Patrols advanced 2/6 -> 3/6",
		},
		{
			EntryType: repo.EntryTypeNote,
			Summary:   "Scribed *special* [notes] <tag> | underscore _ and `code`",
		},
	}
	for _, entry := range entries {
		entry.CampaignID = campaign.ID
		if _, err := rp.AppendLog(ctx, entry); err != nil {
			t.Fatalf("AppendLog(%q): %v", entry.Summary, err)
		}
	}

	normalizeLogTimestamps(t, svc, campaign.ID)
	return svc
}

// normalizeLogTimestamps pins wall-clock timestamps so golden exports do not
// depend on when the test runs.
func normalizeLogTimestamps(t *testing.T, svc *Service, campaignID string) {
	t.Helper()

	ctx := context.Background()
	rp := repo.New(svc.db)
	entries, err := rp.ListLog(ctx, campaignID, 0)
	if err != nil {
		t.Fatalf("ListLog: %v", err)
	}
	for i, entry := range entries {
		ts := fmt.Sprintf("2026-12-06T10:%02d:00Z", i)
		if _, err := svc.db.ExecContext(ctx,
			`UPDATE session_log SET timestamp = ? WHERE id = ?`, ts, entry.ID,
		); err != nil {
			t.Fatalf("pin timestamp for entry %d: %v", entry.ID, err)
		}
	}
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal fixture details: %v", err)
	}
	return string(data)
}

func checkGolden(t *testing.T, path, got string) {
	t.Helper()

	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create golden dir: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden %s: %v", path, err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s (run with -update to create): %v", path, err)
	}
	if got != string(want) {
		t.Errorf("golden mismatch for %s\n--- got ---\n%s\n--- want ---\n%s", path, got, string(want))
	}
}

func TestRenderStructuredDetails(t *testing.T) {
	cases := []struct {
		name   string
		entry  repo.SessionLog
		want   []string
		reject []string
	}{
		{
			name: "hex note",
			entry: repo.SessionLog{
				EntryType:   repo.EntryTypeNote,
				DetailsJSON: mustJSON(t, hexNoteDetails{Q: 1, R: 2, Notes: "## Cache\n\n- rope"}),
			},
			want: []string{"- Hex: 04.05", "## Cache", "- rope"},
		},
		{
			name: "cleared note",
			entry: repo.SessionLog{
				EntryType:   repo.EntryTypeNote,
				DetailsJSON: mustJSON(t, hexNoteDetails{Q: 1, R: 2}),
			},
			want: []string{"- Hex: 04.05", "Notes cleared"},
		},
		{
			name: "clock adjust",
			entry: repo.SessionLog{
				EntryType:   repo.EntryTypeClock,
				DetailsJSON: mustJSON(t, clockAdjustDetails{Name: "Torches", From: 1, To: 2, Max: 6}),
			},
			want: []string{"Clock: Torches [1/6] -> [2/6]"},
		},
		{
			name: "rumour resolve",
			entry: repo.SessionLog{
				EntryType:   repo.EntryTypeNote,
				DetailsJSON: mustJSON(t, rumourResolveDetails{Title: "Missing courier", TargetQ: 1, TargetR: 2}),
			},
			want: []string{"Rumour: Missing courier", "Target: 04.05", "Status: resolved"},
		},
		{
			name: "stocked hex",
			entry: repo.SessionLog{
				EntryType:   repo.EntryTypeNote,
				DetailsJSON: mustJSON(t, hexActionDetails{Q: 1, R: 0, Terrain: "Fen", Landmark: "Barrow", Encounter: "A grue"}),
			},
			want: []string{"Terrain: Fen", "Landmark: Barrow", "Encounter: A grue"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderDetails(tc.entry)
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("renderDetails missing %q in:\n%s", want, got)
				}
			}
			for _, reject := range tc.reject {
				if strings.Contains(got, reject) {
					t.Errorf("renderDetails unexpectedly contains %q in:\n%s", reject, got)
				}
			}
			if strings.Contains(got, "```json") {
				t.Errorf("renderDetails fell back to raw JSON:\n%s", got)
			}
		})
	}
}
