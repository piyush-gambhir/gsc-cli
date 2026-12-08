package cmd

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/build"
	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/config"
	"github.com/piyush-gambhir/gsc-cli/cli-go/internal/report"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// reportRepo receives bug reports.
const reportRepo = "piyush-gambhir/gsc-cli"

// recentFailure is how old the last failure may be and still be attached by default.
const recentFailure = 15 * time.Minute

// reportHosts are public hosts that are the same for every user. Property URLs
// are private (they identify the user), so they are always scrubbed.
var reportHosts = []string{"searchconsole.googleapis.com", "www.googleapis.com", "oauth2.googleapis.com",
	"iamcredentials.googleapis.com", "accounts.google.com", "github.com"}

func (a *app) reportConfig() report.Config {
	dir, _ := config.Dir()
	return report.Config{
		App:          "gsc",
		Repo:         reportRepo,
		Dir:          dir,
		Version:      build.Version,
		Commit:       build.Commit,
		Auth:         a.reportAuthType(),
		AllowedHosts: reportHosts,
	}
}

// reportAuthType names the auth method in use, never a credential.
func (a *app) reportAuthType() string {
	switch {
	case a.accessToken != "" || os.Getenv("GSC_ACCESS_TOKEN") != "":
		return "access_token"
	case a.credentials != "" || os.Getenv("GSC_CREDENTIALS") != "":
		return "credentials_file"
	}
	cfg, _, err := a.loadConfig()
	if err != nil {
		return ""
	}
	if p, ok := cfg.Profiles[cfg.SelectProfile(a.profile)]; ok {
		return p.Auth
	}
	return ""
}

func (a *app) reportBugCmd() *cobra.Command {
	var title, desc string
	var noLast, last bool
	c := &cobra.Command{
		Use:     "report-bug",
		Aliases: []string{"bug", "report"},
		Short:   "Report a bug in this CLI to its maintainers (scrubbed GitHub issue)",
		Long: `Report a bug in this CLI as a public GitHub issue on ` + reportRepo + `.

Use it when the CLI itself misbehaves: a crash, wrong or missing output, a
confusing error, a flag that does not work, or a missing feature you needed.
Not for login problems, typos, permission errors, quota limits or Google outages.

The last failed gsc command (if it failed in the last 15 minutes) is attached
automatically. Everything is scrubbed before it leaves your machine: the
command keeps only its words and flag names, and tokens, emails, URLs (your
property URLs included), hosts, IPs, ids and quoted text are removed from the
error and from your title and description, as are the values you typed if
Google echoes them back. The report includes the CLI version, OS and auth
method, never your properties or account.

Reports are public. To turn reporting off, set NO_BUG_REPORTS=1 (every CLI by
this author) or GSC_NO_BUG_REPORTS=1 (this one): nothing is recorded and
report-bug refuses to file.

Filed with the GitHub CLI (gh) when it is installed and signed in; an open
report with the same title gets a comment instead of a duplicate. Without gh,
a prefilled link to open the issue is printed. At most 5 reports a day.
--dry-run shows the report without filing it. Needs no Google credentials and
is not blocked by --read-only.`,
		Example: `  gsc report-bug -t "top queries ignores --last" -d "Ran top queries --last 7d; rows covered 28 days"
  gsc report-bug -t "crash on inspect --file" --dry-run`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rc := a.reportConfig()
			r := report.Report{Title: title, Description: desc}
			if !noLast {
				f, err := report.LastFailure(rc)
				switch {
				case err == nil && (last || failedRecently(f.At)):
					r.Failure = f
				case last:
					return withKind(kindUsage, err)
				}
			}
			machine := a.format == "json" || a.format == "yaml"
			if a.dryRun {
				t, body := report.Preview(rc, r)
				if machine {
					return a.print(map[string]any{"title": t, "body": body, "repo": rc.Repo})
				}
				fmt.Fprintf(a.out, "Title: %s\n\n%s", t, body)
				return nil
			}
			res, err := report.Submit(rc, r)
			if err != nil {
				return withKind(kindUsage, err)
			}
			switch res.Action {
			case "created":
				a.info("Filed %s", res.URL)
			case "commented":
				a.info("An open report has the same title; added this occurrence to %s", res.URL)
			default:
				a.info("GitHub CLI (gh) is not available or not signed in. Open this link to file the report:")
			}
			if machine {
				return a.print(res)
			}
			fmt.Fprintln(a.out, res.URL)
			return nil
		},
	}
	c.Flags().StringVarP(&title, "title", "t", "", "One line: what broke (required)")
	c.Flags().StringVarP(&desc, "description", "d", "", "What you ran, what you expected, what happened instead")
	c.Flags().BoolVar(&last, "last", false, "Attach the last failed command even if it is older than 15 minutes")
	c.Flags().BoolVar(&noLast, "no-last", false, "Do not attach the last failed command")
	c.MarkFlagsMutuallyExclusive("last", "no-last")
	return c
}

func failedRecently(at string) bool {
	t, err := time.Parse(time.RFC3339, at)
	return err == nil && time.Since(t) < recentFailure
}

// maskedCommandLine renders args with every value replaced, for bug reports,
// and returns the values so they can be removed from the error text too.
func maskedCommandLine(root *cobra.Command, args []string) (string, []string) {
	cur := root
	isCommand := func(word string, _ int) bool {
		for _, c := range cur.Commands() {
			if c.Name() == word || slices.Contains(c.Aliases, word) {
				cur = c
				return true
			}
		}
		return false
	}
	takesValue := func(name string) bool {
		for c := cur; c != nil; c = c.Parent() {
			for _, fs := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
				var f *pflag.Flag
				if len(name) == 1 {
					f = fs.ShorthandLookup(name)
				} else {
					f = fs.Lookup(name)
				}
				if f != nil {
					return f.NoOptDefVal == ""
				}
			}
		}
		return false
	}
	return report.MaskArgsValues("gsc", args, isCommand, takesValue)
}

// recordFailure keeps a scrubbed copy of a failed command for report-bug.
func (a *app) recordFailure(root *cobra.Command, args []string, err error) {
	if len(args) > 0 && (args[0] == "report-bug" || args[0] == "bug" || args[0] == "report") {
		return
	}
	rc := a.reportConfig()
	masked, values := maskedCommandLine(root, args)
	rc.Values = values
	report.RecordFailure(rc, masked, err)
}

// crashed is printed when a command panics.
func crashed(r any) string {
	msg := fmt.Sprintf("gsc crashed: %v\n", strings.TrimSpace(fmt.Sprint(r)))
	if off, _ := report.Disabled("gsc"); !off {
		msg += "This is a bug. Report it (details are scrubbed first):\n  gsc report-bug -t \"crash: <what you ran>\"\n"
	}
	return msg
}
