package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/client"
)

func TestExportReusesFinalDateProbe(t *testing.T) {
	isolate(t)
	t.Setenv("GSC_ACCESS_TOKEN", "env-token")
	f := newFake(t)
	var probes []string
	f.query = func(req client.QueryRequest) client.QueryResponse {
		if len(req.Dimensions) == 1 && req.Dimensions[0] == "date" {
			probes = append(probes, req.DataState)
		}
		return defaultQuery(req)
	}
	dir := t.TempDir()
	r := cli(t, f, now, "", "export", "-s", "sc-domain:example.com", "--last", "3d", "-d", "query", "--out", dir, "-o", "json")
	if r.code != 0 {
		t.Fatalf("export failed: %s", r.errOut)
	}
	if len(probes) != 1 || probes[0] != "final" {
		t.Fatalf("expected 1 final latestDate probe, got %v", probes)
	}
	var m struct {
		Days map[string]struct {
			Preliminary bool `json:"preliminary"`
		} `json:"days"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if len(m.Days) != 3 {
		t.Fatalf("expected 3 days in manifest, got %v", m.Days)
	}
	for day, rec := range m.Days {
		if rec.Preliminary {
			t.Fatalf("day %s unexpectedly marked preliminary when finalThrough=2026-09-30", day)
		}
	}
}

func TestExportEmptyFinalProbePreservesElevenDayFallback(t *testing.T) {
	isolate(t)
	t.Setenv("GSC_ACCESS_TOKEN", "env-token")
	f := newFake(t)
	var probes []string
	f.query = func(req client.QueryRequest) client.QueryResponse {
		if len(req.Dimensions) == 1 && req.Dimensions[0] == "date" {
			probes = append(probes, req.DataState)
			return client.QueryResponse{}
		}
		return defaultQuery(req)
	}
	dir := t.TempDir()
	r := cli(t, f, now, "", "export", "-s", "sc-domain:example.com", "--last", "2d", "-d", "query", "--out", dir, "-o", "json")
	if r.code != 0 {
		t.Fatalf("export failed: %s", r.errOut)
	}
	if len(probes) != 1 || probes[0] != "final" {
		t.Fatalf("expected 1 final latestDate probe, got %v", probes)
	}
	var m struct {
		Days map[string]struct {
			Preliminary bool `json:"preliminary"`
		} `json:"days"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	// now is 2026-10-03; raw zero latest must keep export.go's AddDays(-11) fallback (2026-09-22),
	// not finalize()'s AddDays(-3) range fallback (2026-09-30), so 2026-09-29..30 stay preliminary.
	if len(m.Days) != 2 {
		t.Fatalf("expected 2 days in manifest, got %v", m.Days)
	}
	for day, rec := range m.Days {
		if !rec.Preliminary {
			t.Fatalf("day %s must stay preliminary when raw final probe is empty", day)
		}
	}
}

func TestExportDataStateAllStillProbesFinalSeparately(t *testing.T) {
	isolate(t)
	t.Setenv("GSC_ACCESS_TOKEN", "env-token")
	f := newFake(t)
	var probes []string
	f.query = func(req client.QueryRequest) client.QueryResponse {
		if len(req.Dimensions) == 1 && req.Dimensions[0] == "date" {
			probes = append(probes, req.DataState)
		}
		return defaultQuery(req)
	}
	dir := t.TempDir()
	r := cli(t, f, now, "", "export", "-s", "sc-domain:example.com", "--last", "2d", "--data-state", "all", "-d", "query", "--out", dir, "-o", "json")
	if r.code != 0 {
		t.Fatalf("export failed: %s", r.errOut)
	}
	if len(probes) != 2 || probes[0] != "all" || probes[1] != "final" {
		t.Fatalf("expected [all final] probes, got %v", probes)
	}
}
