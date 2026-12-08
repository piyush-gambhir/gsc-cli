package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/client"
)

// fakeGH puts a gh stub first on PATH that logs each call and answers
// `issue list` with listJSON; it returns the log path.
func fakeGH(t *testing.T, listJSON string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	binDir := t.TempDir()
	logPath := filepath.Join(binDir, "calls.log")
	script := `#!/bin/sh
echo "ARGS: $*" >> "` + logPath + `"
case "$1 $2" in
  "issue list") printf '%s' '` + listJSON + `' ;;
  "issue create") cat >> "` + logPath + `"; echo "https://github.com/piyush-gambhir/gsc-cli/issues/42" ;;
  "issue comment") cat >> "` + logPath + `" ;;
esac
`
	if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return logPath
}

func TestReportBugFilesScrubbedIssueWithLastFailure(t *testing.T) {
	isolate(t)
	t.Setenv("GSC_NO_UPDATE_NOTIFIER", "1")
	log := fakeGH(t, `[]`)
	f := newFake(t)
	f.sites = []client.SiteEntry{{SiteURL: "https://shop.example-private.com/", PermissionLevel: "siteOwner"}}
	f.inspect = func(string) (int, string) {
		return 403, `{"error":{"code":403,"message":"User bob@acme.com has no access to https://shop.example-private.com/"}}`
	}
	t.Setenv("GSC_ACCESS_TOKEN", "ya29.privatetoken0123456789")
	if r := cli(t, f, now, "", "inspect", "https://shop.example-private.com/p/1", "-s", "https://shop.example-private.com/"); r.code == 0 {
		t.Fatalf("expected inspect to fail: %q", r.out)
	}
	t.Setenv("GSC_ACCESS_TOKEN", "")
	r := cli(t, f, now, "", "report-bug", "-t", "inspect fails for bob@acme.com", "-d", "on sc-domain:example-private.com", "-o", "json")
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	var res struct{ Action, URL string }
	if err := json.Unmarshal([]byte(r.out), &res); err != nil || res.Action != "created" || !strings.HasSuffix(res.URL, "/issues/42") {
		t.Fatalf("result = %q (%v)", r.out, err)
	}
	calls, _ := os.ReadFile(log)
	c := string(calls)
	for _, want := range []string{"issue create -R piyush-gambhir/gsc-cli --title [gsc] inspect fails for <email>",
		"--label agent-report", "gsc inspect <value> -s <value>", "### Error", "sc-domain:<host>"} {
		if !strings.Contains(c, want) {
			t.Errorf("gh calls lack %q:\n%s", want, c)
		}
	}
	for _, leak := range []string{"example-private", "bob@", "privatetoken"} {
		if strings.Contains(c, leak) {
			t.Errorf("report leaked %q:\n%s", leak, c)
		}
	}
}

func TestReportBugCommentsOnDuplicateAndDryRunFilesNothing(t *testing.T) {
	isolate(t)
	t.Setenv("GSC_NO_UPDATE_NOTIFIER", "1")
	log := fakeGH(t, `[{"number":7,"title":"[gsc] crash on list","url":"https://github.com/piyush-gambhir/gsc-cli/issues/7"}]`)
	f := newFake(t)
	if r := cli(t, f, now, "", "report-bug", "-t", "crash on list", "--dry-run"); r.code != 0 || !strings.Contains(r.out, "Title: [gsc] crash on list") {
		t.Fatalf("dry run: %d %q %q", r.code, r.out, r.errOut)
	}
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("dry run called gh: %s", calls)
	}
	r := cli(t, f, now, "", "report-bug", "-t", "crash on list", "-o", "json", "--read-only")
	if r.code != 0 || !strings.Contains(r.out, `"commented"`) || !strings.Contains(r.out, "/issues/7") {
		t.Fatalf("duplicate: %d %q %q", r.code, r.out, r.errOut)
	}
	if calls, _ := os.ReadFile(log); !strings.Contains(string(calls), "ARGS: issue comment 7") || strings.Contains(string(calls), "issue create") {
		t.Fatalf("expected a comment on #7, got:\n%s", calls)
	}
	if f.total() != 0 {
		t.Fatalf("report-bug called Google %d times", f.total())
	}
}

func TestReportBugWithoutGHPrintsLink(t *testing.T) {
	isolate(t)
	t.Setenv("GSC_NO_UPDATE_NOTIFIER", "1")
	t.Setenv("PATH", t.TempDir()) // no gh on PATH
	r := cli(t, newFake(t), now, "", "report-bug", "-t", "something broke")
	if r.code != 0 || !strings.HasPrefix(r.out, "https://github.com/piyush-gambhir/gsc-cli/issues/new?") {
		t.Fatalf("%d %q %q", r.code, r.out, r.errOut)
	}
}
