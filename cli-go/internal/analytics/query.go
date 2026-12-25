package analytics

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/output"
)

type Querier interface {
	Query(ctx context.Context, site string, req client.QueryRequest) (*client.QueryResponse, error)
}

const (
	DefaultLimit = 1000
	maxPages     = 2000
)

type Result struct {
	Site                string
	Request             client.QueryRequest
	Aggregation         string
	FirstIncompleteDate string
	FirstIncompleteHour string
	MetadataReturned    bool
	Complete            bool
	Requests            int
	Rollup              string
	Rows                []client.Row
}

func (r *Result) header() []kv {
	return []kv{
		{"site", r.Site}, {"start", r.Request.StartDate}, {"end", r.Request.EndDate},
		{"type", orDefault(r.Request.Type, "web")}, {"data_state", orDefault(r.Request.DataState, "final")},
		{"dimensions", nonNil(r.Request.Dimensions)}, {"aggregation", nullable(r.Aggregation)},
		{"first_incomplete_date", nullable(r.FirstIncompleteDate)}, {"first_incomplete_hour", nullable(r.FirstIncompleteHour)},
		{"metadata_returned", r.MetadataReturned}, {"row_count", len(r.Rows)}, {"complete", r.Complete},
		{"requests", r.Requests}, {"rollup", nullable(r.Rollup)},
	}
}

func (r *Result) MarshalJSON() ([]byte, error) {
	dims := r.Request.Dimensions
	// Pre-size once to avoid repeated buffer growth and per-row RawMessage
	// double-encoding on large 25k-row Search Analytics pages.
	est := 256 + len(r.Rows)*(96+len(dims)*48)
	buf := make([]byte, 0, est)
	buf = appendObjectInto(buf, r.header(), false)
	buf = append(buf, `,"rows":[`...)
	for i, row := range r.Rows {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = appendRowJSON(buf, dims, row)
	}
	buf = append(buf, "]}"...)
	return buf, nil
}

// WriteIndentedJSON writes the same 2-space indented JSON as json.Encoder on
// Result directly to w without buffering a compact copy and re-parsing it in
// json.Indent.
func (r *Result) WriteIndentedJSON(w io.Writer) error {
	bw := bufio.NewWriterSize(w, 64*1024)
	buf := make([]byte, 0, 256)
	dims := r.Request.Dimensions
	buf = append(buf, "{\n"...)
	for _, f := range r.header() {
		buf = append(buf, "  "...)
		buf = appendJSONString(buf, f.k)
		buf = append(buf, ": "...)
		if ss, ok := f.v.([]string); ok {
			if len(ss) == 0 {
				buf = append(buf, "[]"...)
			} else {
				buf = append(buf, "[\n"...)
				for i, s := range ss {
					if i > 0 {
						buf = append(buf, ",\n"...)
					}
					buf = append(buf, "    "...)
					buf = appendJSONString(buf, s)
				}
				buf = append(buf, "\n  ]"...)
			}
		} else {
			buf = appendJSONValue(buf, f.v)
		}
		buf = append(buf, ",\n"...)
	}
	if len(r.Rows) == 0 {
		buf = append(buf, "  \"rows\": []\n}\n"...)
		if _, err := bw.Write(buf); err != nil {
			return err
		}
		return bw.Flush()
	}
	buf = append(buf, "  \"rows\": [\n"...)
	if _, err := bw.Write(buf); err != nil {
		return err
	}
	// Pre-encode quoted dimension keys once instead of per row.
	dimKeys := make([][]byte, len(dims))
	for i, d := range dims {
		k := appendJSONString(nil, d)
		dimKeys[i] = append(k, ": "...)
	}
	for i, row := range r.Rows {
		buf = buf[:0]
		if i > 0 {
			buf = append(buf, ",\n"...)
		}
		buf = append(buf, "    {\n"...)
		for j := range dims {
			buf = append(buf, "      "...)
			buf = append(buf, dimKeys[j]...)
			if j < len(row.Keys) {
				buf = appendJSONString(buf, row.Keys[j])
			} else {
				buf = append(buf, "null"...)
			}
			buf = append(buf, ",\n"...)
		}
		buf = append(buf, "      \"clicks\": "...)
		buf = appendJSONFloat(buf, row.Clicks)
		buf = append(buf, ",\n      \"impressions\": "...)
		buf = appendJSONFloat(buf, row.Impressions)
		buf = append(buf, ",\n      \"ctr\": "...)
		buf = appendJSONFloat(buf, row.CTR)
		buf = append(buf, ",\n      \"position\": "...)
		buf = appendJSONFloat(buf, row.Position)
		buf = append(buf, "\n    }"...)
		if _, err := bw.Write(buf); err != nil {
			return err
		}
	}
	if _, err := bw.WriteString("\n  ]\n}\n"); err != nil {
		return err
	}
	return bw.Flush()
}

// WriteYAML writes block-style YAML matching output.printYAML directly to w
// without round-tripping through JSON and yaml.Node.
func (r *Result) WriteYAML(w io.Writer) error {
	bw := bufio.NewWriterSize(w, 64*1024)
	buf := make([]byte, 0, 256)
	dims := r.Request.Dimensions
	for _, f := range r.header() {
		buf = append(buf, f.k...)
		buf = append(buf, ':')
		if ss, ok := f.v.([]string); ok {
			if len(ss) == 0 {
				buf = append(buf, " []\n"...)
			} else {
				buf = append(buf, '\n')
				for _, s := range ss {
					buf = append(buf, "  - "...)
					buf = appendYAMLScalar(buf, s)
					buf = append(buf, '\n')
				}
			}
		} else {
			buf = append(buf, ' ')
			switch x := f.v.(type) {
			case nil:
				buf = append(buf, "null"...)
			case string:
				buf = appendYAMLScalar(buf, x)
			case bool:
				if x {
					buf = append(buf, "true"...)
				} else {
					buf = append(buf, "false"...)
				}
			case int:
				buf = strconv.AppendInt(buf, int64(x), 10)
			default:
				b, _ := yaml.Marshal(x)
				buf = append(buf, bytesTrimRightNL(b)...)
			}
			buf = append(buf, '\n')
		}
	}
	if len(r.Rows) == 0 {
		buf = append(buf, "rows: []\n"...)
		if _, err := bw.Write(buf); err != nil {
			return err
		}
		return bw.Flush()
	}
	buf = append(buf, "rows:\n"...)
	if _, err := bw.Write(buf); err != nil {
		return err
	}
	// Pre-encode dimension keys once per query.
	yamlKeys := make([][]byte, len(dims))
	for i, d := range dims {
		var kb []byte
		kb = appendYAMLScalar(kb, d)
		yamlKeys[i] = append(kb, ": "...)
	}
	for _, row := range r.Rows {
		buf = buf[:0]
		first := true
		for j := range dims {
			if first {
				buf = append(buf, "  - "...)
				first = false
			} else {
				buf = append(buf, "    "...)
			}
			buf = append(buf, yamlKeys[j]...)
			if j < len(row.Keys) {
				buf = appendYAMLScalar(buf, row.Keys[j])
			} else {
				buf = append(buf, "null"...)
			}
			buf = append(buf, '\n')
		}
		if first {
			buf = append(buf, "  - clicks: "...)
		} else {
			buf = append(buf, "    clicks: "...)
		}
		buf = appendJSONFloat(buf, row.Clicks)
		buf = append(buf, "\n    impressions: "...)
		buf = appendJSONFloat(buf, row.Impressions)
		buf = append(buf, "\n    ctr: "...)
		buf = appendJSONFloat(buf, row.CTR)
		buf = append(buf, "\n    position: "...)
		buf = appendJSONFloat(buf, row.Position)
		buf = append(buf, '\n')
		if _, err := bw.Write(buf); err != nil {
			return err
		}
	}
	return bw.Flush()
}

func bytesTrimRightNL(b []byte) []byte {
	for len(b) > 0 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
	}
	return b
}

// appendYAMLScalar emits a safe plain scalar directly when unambiguous in YAML
// 1.2 (the common case for Search Analytics queries and URLs), and delegates
// anything else to go.yaml.in/yaml/v3 so quoting matches output.printYAML.
func appendYAMLScalar(dst []byte, s string) []byte {
	if isSafeYAMLPlain(s) {
		return append(dst, s...)
	}
	if !utf8.ValidString(s) || strings.ContainsAny(s, "\r\n\u2028\u2029") {
		return appendJSONString(dst, s)
	}
	b, err := yaml.Marshal(s)
	if err != nil {
		return appendJSONString(dst, s)
	}
	return append(dst, bytesTrimRightNL(b)...)
}

func isSafeYAMLPlain(s string) bool {
	if len(s) == 0 {
		return false
	}
	// Leading byte must be ASCII letter (safe from YAML numbers, dates,
	// indicators, quotes, and leading whitespace).
	c0 := s[0]
	if !((c0 >= 'a' && c0 <= 'z') || (c0 >= 'A' && c0 <= 'Z')) {
		return false
	}
	if s[len(s)-1] == ' ' || s[len(s)-1] == ':' {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b >= 0x7f {
			return false
		}
		switch b {
		case '#', '"', '\'', '\\', '[', ']', '{', '}', ',', '`':
			return false
		case ':':
			// ':' followed by space or tab is a mapping separator.
			if i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\t') {
				return false
			}
		}
	}
	switch strings.ToLower(s) {
	case "true", "false", "null", "nan", "inf":
		return false
	}
	return true
}

func (r *Result) Table() output.Table {
	t := output.Table{
		Columns: append(slices.Clone(r.Request.Dimensions), "clicks", "impressions", "ctr", "position"),
		Rows:    make([][]any, len(r.Rows)),
		Human:   MetricFormats,
	}
	for i, row := range r.Rows {
		t.Rows[i] = rowCells(r.Request.Dimensions, row)
	}
	return t
}

var MetricFormats = map[string]func(any) string{
	"ctr": output.Percent, "ctr_prev": output.Percent, "position": output.Fixed2, "position_prev": output.Fixed2,
	"position_delta": output.Fixed2, "clicks_pct": output.Percent, "impressions_pct": output.Percent,
	"ctr_delta_pp": output.Points, "expected_ctr": output.Percent, "share": output.Percent,
}

func rowCells(dims []string, row client.Row) []any {
	cells := make([]any, 0, len(dims)+4)
	for i := range dims {
		cells = append(cells, key(row, i))
	}
	return append(cells, row.Clicks, row.Impressions, row.CTR, row.Position)
}

func key(row client.Row, i int) any {
	if i < len(row.Keys) {
		return row.Keys[i]
	}
	return nil
}

func appendRowJSON(dst []byte, dims []string, row client.Row) []byte {
	dst = append(dst, '{')
	for i, d := range dims {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = appendJSONString(dst, d)
		dst = append(dst, ':')
		if i < len(row.Keys) {
			dst = appendJSONString(dst, row.Keys[i])
		} else {
			dst = append(dst, "null"...)
		}
	}
	if len(dims) > 0 {
		dst = append(dst, ',')
	}
	dst = append(dst, `"clicks":`...)
	dst = appendJSONFloat(dst, row.Clicks)
	dst = append(dst, `,"impressions":`...)
	dst = appendJSONFloat(dst, row.Impressions)
	dst = append(dst, `,"ctr":`...)
	dst = appendJSONFloat(dst, row.CTR)
	dst = append(dst, `,"position":`...)
	dst = appendJSONFloat(dst, row.Position)
	return append(dst, '}')
}

func Fetch(ctx context.Context, q Querier, site string, req client.QueryRequest, limit int, all bool, progress func(rows int)) (*Result, error) {
	if limit <= 0 {
		limit = DefaultLimit
	}
	res := &Result{Site: site, Request: req, Rows: []client.Row{}}
	offset := req.StartRow
	var lastFirst []string
	for page := 0; ; page++ {
		if page >= maxPages {
			return nil, fmt.Errorf("stopped after %d pages without reaching the end; narrow the query", maxPages)
		}
		size := MaxRowLimit
		if !all {
			size = min(MaxRowLimit, limit-len(res.Rows))
		}
		pageReq := req
		pageReq.RowLimit, pageReq.StartRow = size, offset
		resp, err := q.Query(ctx, site, pageReq)
		res.Requests++
		if err != nil {
			if len(res.Rows) > 0 {
				return nil, fmt.Errorf("page %d failed after %d rows were fetched; nothing was printed: %w", page+1, len(res.Rows), err)
			}
			return nil, err
		}
		if page == 0 {
			res.Aggregation = resp.ResponseAggregationType
			if resp.Metadata != nil {
				res.MetadataReturned = true
				res.FirstIncompleteDate, res.FirstIncompleteHour = resp.Metadata.FirstIncompleteDate, resp.Metadata.FirstIncompleteHour
			}
		}
		if len(resp.Rows) > 0 {
			if page > 0 && slices.Equal(resp.Rows[0].Keys, lastFirst) && len(lastFirst) > 0 {
				return nil, fmt.Errorf("pagination did not advance at row %d; stopping to avoid duplicates", offset)
			}
			lastFirst = resp.Rows[0].Keys
		}
		if len(resp.Rows) == 0 {
			res.Complete = true
			return res, nil
		}
		res.Rows = append(res.Rows, resp.Rows...)
		if progress != nil && page > 0 {
			progress(len(res.Rows))
		}
		offset += len(resp.Rows)
		if !all && len(res.Rows) >= limit {
			return res, nil
		}
	}
}

type kv struct {
	k string
	v any
}

func object(fields []kv) json.RawMessage {
	buf := make([]byte, 0, len(fields)*32+2)
	return appendObjectInto(buf, fields, true)
}

func appendObjectInto(dst []byte, fields []kv, closeBrace bool) []byte {
	dst = append(dst, '{')
	for i, f := range fields {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = appendJSONString(dst, f.k)
		dst = append(dst, ':')
		dst = appendJSONValue(dst, f.v)
	}
	if closeBrace {
		dst = append(dst, '}')
	}
	return dst
}

func appendJSONValue(dst []byte, v any) []byte {
	switch x := v.(type) {
	case nil:
		return append(dst, "null"...)
	case string:
		return appendJSONString(dst, x)
	case bool:
		if x {
			return append(dst, "true"...)
		}
		return append(dst, "false"...)
	case float64:
		return appendJSONFloat(dst, x)
	case int:
		return strconv.AppendInt(dst, int64(x), 10)
	case json.RawMessage:
		if len(x) == 0 {
			return append(dst, "null"...)
		}
		return append(dst, x...)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return append(dst, "null"...)
		}
		return append(dst, b...)
	}
}

// appendJSONFloat matches encoding/json's float64 formatting for finite values.
func appendJSONFloat(dst []byte, f float64) []byte {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return append(dst, "null"...)
	}
	abs := math.Abs(f)
	fmtByte := byte('f')
	if abs != 0 && (abs < 1e-6 || abs >= 1e21) {
		fmtByte = 'e'
	}
	dst = strconv.AppendFloat(dst, f, fmtByte, -1, 64)
	if fmtByte == 'e' {
		// Go's encoding/json strips the leading '+' in exponent? No, it strips
		// leading zero from e-07 -> e-7; strconv matches floatEncoder.
		n := len(dst)
		if n >= 4 && dst[n-4] == 'e' && dst[n-3] == '-' && dst[n-2] == '0' {
			dst[n-2] = dst[n-1]
			dst = dst[:n-1]
		}
	}
	return dst
}

const hexDigits = "0123456789abcdef"

// appendJSONString matches encoding/json's default string escaping (including
// <, >, &, U+2028, U+2029, and invalid UTF-8 replacement) without allocating
// a buffer or invoking reflection.
func appendJSONString(dst []byte, s string) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(s); {
		if b := s[i]; b < utf8.RuneSelf {
			if b >= 0x20 && b != '\\' && b != '"' && b != '<' && b != '>' && b != '&' {
				i++
				continue
			}
			dst = append(dst, s[start:i]...)
			switch b {
			case '\\', '"':
				dst = append(dst, '\\', b)
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			default:
				dst = append(dst, '\\', 'u', '0', '0', hexDigits[b>>4], hexDigits[b&0xF])
			}
			i++
			start = i
			continue
		}
		c, size := utf8.DecodeRuneInString(s[i:])
		if c == utf8.RuneError && size == 1 {
			dst = append(dst, s[start:i]...)
			dst = append(dst, "\xef\xbf\xbd"...)
			i += size
			start = i
			continue
		}
		if c == '\u2028' || c == '\u2029' {
			dst = append(dst, s[start:i]...)
			dst = append(dst, '\\', 'u', '2', '0', '2', hexDigits[c&0xF])
			i += size
			start = i
			continue
		}
		i += size
	}
	dst = append(dst, s[start:]...)
	return append(dst, '"')
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func RowJSON(dims []string, row client.Row) []byte {
	return appendRowJSON(make([]byte, 0, 96+len(dims)*48), dims, row)
}
