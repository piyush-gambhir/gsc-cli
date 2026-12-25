package analytics

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/output"
)

func TestResultFastJSONAndYAMLParity(t *testing.T) {
	cases := []*Result{
		{
			Site:                "sc-domain:example.com",
			Request:             client.QueryRequest{StartDate: "2026-09-01", EndDate: "2026-09-30", Dimensions: []string{"query", "page"}},
			Aggregation:         "byPage",
			FirstIncompleteDate: "2026-09-29",
			Complete:            true,
			Requests:            3,
			Rows: []client.Row{
				{Keys: []string{"shoes", "https://example.com/a?x=1&y=2"}, Clicks: 3, Impressions: 40, CTR: 0.075, Position: 4.2},
				{Keys: []string{"yes", "0012"}, Clicks: 0, Impressions: 1000000, CTR: 1e-7, Position: 1.5},
				{Keys: []string{"true", "null"}, Clicks: 1e22, Impressions: 1e20, CTR: 1e-6, Position: 1e-100},
				{Keys: []string{"a: b # c", "https://example.com/<tag>&\"q\""}, Clicks: 1, Impressions: 2, CTR: 0.5, Position: 1},
				{Keys: []string{"line1\nline2", "leading space "}, Clicks: 1, Impressions: 1, CTR: 1, Position: 1},
				{Keys: []string{"", "東京\u2028\u2029"}, Clicks: 2, Impressions: 4, CTR: 0.5, Position: 2},
				{Keys: []string{"bad\xffutf8"}, Clicks: 1, Impressions: 1, CTR: 1, Position: 1},
				{Keys: []string{"single 'quote'", "- item"}, Clicks: 1, Impressions: 1, CTR: 1, Position: 1},
				{Keys: []string{"false", "nan"}, Clicks: 0, Impressions: 0, CTR: 0, Position: 0},
				{Keys: []string{"trailing:", "tab\there"}, Clicks: 1, Impressions: 1, CTR: 1, Position: 1},
			},
		},
		{
			Site:    "https://example.com/",
			Request: client.QueryRequest{StartDate: "2026-09-01", EndDate: "2026-09-01"},
			Rows:    []client.Row{{Clicks: 10, Impressions: 100, CTR: 0.1, Position: 2.5}},
		},
		{
			Site:    "https://example.com/",
			Request: client.QueryRequest{StartDate: "2026-09-01", EndDate: "2026-09-01", Dimensions: []string{"query"}},
			Rows:    []client.Row{},
		},
	}

	for idx, r := range cases {
		var fastJSON, refJSON bytes.Buffer
		if err := output.Print(&fastJSON, "json", r); err != nil {
			t.Fatalf("case %d json print: %v", idx, err)
		}
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatalf("case %d json.Marshal: %v", idx, err)
		}
		if err := json.Indent(&refJSON, raw, "", "  "); err != nil {
			t.Fatalf("case %d json.Indent: %v", idx, err)
		}
		refJSON.WriteByte('\n')
		if !bytes.Equal(fastJSON.Bytes(), refJSON.Bytes()) {
			t.Fatalf("case %d indented JSON mismatch:\nFAST:\n%s\nREF:\n%s", idx, fastJSON.String(), refJSON.String())
		}

		// Verify RowJSON matches JSON output for each row.
		for ri, row := range r.Rows {
			rb := RowJSON(r.Request.Dimensions, row)
			var rowMap map[string]any
			if err := json.Unmarshal(rb, &rowMap); err != nil {
				t.Fatalf("case %d row %d invalid RowJSON %q: %v", idx, ri, rb, err)
			}
		}

		var fastYAML bytes.Buffer
		if err := output.Print(&fastYAML, "yaml", r); err != nil {
			t.Fatalf("case %d yaml print: %v", idx, err)
		}
		var gotY map[string]any
		if err := yaml.Unmarshal(fastYAML.Bytes(), &gotY); err != nil {
			t.Fatalf("case %d invalid YAML: %v\n%s", idx, err, fastYAML.String())
		}
		gotRows, ok := gotY["rows"].([]any)
		if !ok || len(gotRows) != len(r.Rows) {
			t.Fatalf("case %d yaml rows len mismatch: %#v", idx, gotY["rows"])
		}
		for ri, row := range r.Rows {
			gotRow := gotRows[ri].(map[string]any)
			for di, dim := range r.Request.Dimensions {
				if di >= len(row.Keys) {
					if gotRow[dim] != nil {
						t.Fatalf("case %d row %d dim %q want nil got %#v", idx, ri, dim, gotRow[dim])
					}
					continue
				}
				want := row.Keys[di]
				if idx == 0 && ri == 6 && di == 0 {
					// Invalid UTF-8 byte is replaced with U+FFFD (matching JSON).
					want = "bad\ufffdutf8"
				}
				if gotRow[dim] != want {
					t.Fatalf("case %d row %d dim %q got %#v want %#v", idx, ri, dim, gotRow[dim], want)
				}
			}
		}
	}
}

func TestAppendJSONFloatMatchesStdlib(t *testing.T) {
	vals := []float64{0, math.Copysign(0, -1), 1, -1, 0.075, 4.2, 1e-6, 1e-7, 1e-100, 1e20, 1e21, 1e22, 1234567.89, 1e-5}
	for _, v := range vals {
		got := string(appendJSONFloat(nil, v))
		wantB, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(wantB) {
			t.Fatalf("float %v: got %q want %q", v, got, string(wantB))
		}
	}
	if got := string(appendJSONFloat(nil, math.NaN())); got != "null" {
		t.Fatalf("NaN: got %q want null", got)
	}
	if got := string(appendJSONFloat(nil, math.Inf(1))); got != "null" {
		t.Fatalf("+Inf: got %q want null", got)
	}
}

func TestAppendJSONStringMatchesStdlib(t *testing.T) {
	vals := []string{"", "plain", "a<b>c&d", "q\"u\\o\nt\re\t", "\x00\x1f", "東京\u2028\u2029", "bad\xffutf8"}
	for _, v := range vals {
		got := string(appendJSONString(nil, v))
		wantB, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(wantB) {
			t.Fatalf("string %q: got %q want %q", v, got, string(wantB))
		}
	}
}

type errWriter struct{ err error }

func (w errWriter) Write([]byte) (int, error) { return 0, w.err }

func TestResultFastWritersPropagateErrors(t *testing.T) {
	want := errors.New("broken pipe")
	r := &Result{Site: "sc-domain:example.com", Request: client.QueryRequest{StartDate: "2026-09-01", EndDate: "2026-09-01", Dimensions: []string{"query"}},
		Rows: []client.Row{{Keys: []string{"a"}}}}
	if err := r.WriteIndentedJSON(errWriter{want}); !errors.Is(err, want) {
		t.Fatalf("WriteIndentedJSON err=%v want %v", err, want)
	}
	if err := r.WriteYAML(errWriter{want}); !errors.Is(err, want) {
		t.Fatalf("WriteYAML err=%v want %v", err, want)
	}
}
