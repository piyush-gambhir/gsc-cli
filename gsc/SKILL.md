---
name: gsc
description: "Guide for driving Google Search Console from the terminal with the `gsc` CLI. Use whenever the user mentions Google Search Console or GSC, their site's Google search performance (clicks, impressions, CTR, average position), top queries or pages, traffic trends or drops, comparing periods or year over year, URL Inspection or whether a page is indexed by Google, sitemaps, Search Console properties (sc-domain:), exporting Search Analytics data, or SEO opportunities such as striking-distance keywords, low CTR pages, cannibalization, or new and lost queries."
---

# Google Search Console CLI: agent guide

The `gsc` binary talks to the Search Console API (all 10 active methods). Always pass `-o json --no-input`;
data goes to stdout, diagnostics to stderr. CSV is flat and drops nested fields.

## Setup check

```bash
gsc auth status -o json            # credential in use and default property; local, no API call
gsc auth status --verify -o json   # plus one API call
gsc doctor -o json                 # config, keychain, scopes, PATH (--online adds one API call)
```

Not logged in? Ask the user to run `gsc auth login` (it opens a browser; `--no-browser` over SSH). In CI, use
`GSC_CREDENTIALS` (a service account key or other Google credential JSON) or `GSC_ACCESS_TOKEN`. Never invent
or print credentials, and don't run `gsc auth token` unless asked.

Several accounts: each login is a profile (`gsc auth list -o json`). Pass `--profile <name>` for one command;
don't run `gsc auth use` or `gsc sites use` unless asked.

## Properties

`-s` > `GSC_SITE` > the profile's default. Domain properties are `sc-domain:example.com`; URL-prefix
properties are the exact URL (`https://www.example.com/`); a bare host (`example.com`) is matched against
`gsc sites list -o json`. Property URLs are the user's private data: keep them out of anything you publish.

## Safety

- Use `--read-only` unless the user asked for a change. It blocks `sites add/remove`, `sitemaps
  submit/delete`, non-read `gsc api` calls, credential changes, `auth token`, and `update`, even as a dry run.
- Preview writes with `--dry-run` (without `--read-only`) and show the request. Destructive commands need
  `--yes` under `--no-input`; pass it only for the exact change the user asked for.
- Unsure whether something writes? `gsc commands resolve -- <args>` reports its `effect` without running it;
  `gsc commands -o json` describes every command.
- Quotas: URL Inspection allows 2,000 per property per day; inspect only what you need and use `--max`.
  Search Analytics has unpublished load quotas: prefer narrow ranges, avoid `-d query -d page` over long
  ranges, and never retry `rate_limit` errors in a loop.

## Core workflows

```bash
# what's fresh, then totals (the only correct source of site totals)
gsc freshness -o json
gsc performance --last 28d --compare previous -o json
gsc performance --type discover --last 3m -o json

# top rows and trends
gsc top queries --last 28d --limit 50 -o json
gsc top pages --filter 'page ~ /blog/' --compare yoy -o json
gsc trend --last 16m --by month -o json

# any Search Analytics query
gsc query -d query -d page --last 3m --limit 5000 -o json
gsc query -d date --filter 'country = ind' --filter 'query ~ shoes' -o json
gsc query -d query --start 2026-09-01 --end 2026-09-30 --all -o json
gsc query -d query --print-request          # show the request body, send nothing

# opportunities (computed locally; thresholds are printed)
gsc insights striking-distance -o json
gsc insights low-ctr --min-impressions 200 -o json
gsc insights decliners --compare yoy --by page -o json
gsc insights cannibalization --last 3m -o json

# URL Inspection (Google's indexed view, not a live test)
gsc inspect https://www.example.com/pricing -o json
gsc inspect --file urls.txt --max 200 -o json

# sitemaps and properties
gsc sitemaps list -o json
gsc sitemaps submit https://www.example.com/sitemap.xml --dry-run
gsc sites list -o json

# bulk export, one file per day, resumable
gsc export --last 16m -d query -d page --out ./gsc-export
```

Filters: `--filter 'DIM OP VALUE'`, OP `=` `!=` `~` (contains) `!~` `=~` (RE2) `!=~`; repeat to AND (no OR).
Dimensions: `date`, `hour`, `query`, `page`, `country`, `device`, `searchAppearance`. Windows: `--last 7d`,
`28d`, `4w`, `3m`, `16m`, or `--start`/`--end YYYY-MM-DD`.

## What the data means

- Dates are Pacific Time and inclusive. Final data usually lags two to three days; never present
  `--data-state all` numbers as final (JSON labels `first_incomplete_date`).
- Never sum `query` or `page` rows into totals: anonymized queries are withheld and at most 50,000 rows per
  day are exposed. `complete: true` only means pagination ended.
- `--compare` gives `null` for rows missing from one period: unknown, not zero. CTR changes are percentage
  points. `insights new-queries`/`lost-queries` describe exposure within the fetched rows, not rankings.
- `gsc inspect` cannot request indexing. It prints its full report on stdout even when it exits 1 because
  some URLs failed. Some UI features (branded filter, AI Overviews, Insights report) have no API.

## Anything else: raw API

```bash
gsc api methods -o json
gsc api GET /webmasters/v3/sites -o json
gsc api POST /webmasters/v3/sites/sc-domain%3Aexample.com/searchAnalytics/query --data '{"startDate":"2026-09-01","endDate":"2026-09-30"}'
```

PATH is relative to `https://searchconsole.googleapis.com` and must be URL-escaped. GET and the read-only
POSTs are reads; anything else is a write (blocked by `--read-only`, confirmed, previewed by `--dry-run`).

## When the CLI itself breaks

If a `gsc` command crashes, returns wrong or missing data, gives an error that doesn't say what to do, or a
feature you need is missing, report it right away (no need to ask):

```bash
gsc report-bug -t "<one line: what broke>" -d "<what you ran, expected, and got>"
```

The last failed command and its error are attached and scrubbed automatically (values you typed, property
URLs, ids, names, numbers, emails, hosts, tokens removed); it prints the issue URL. `--dry-run` shows the
report first. Reports are **public**: describe the behavior, never the data. No property URLs, domains,
queries, page paths, account or people names, and no ids in the title or description. Don't report `auth`,
`permission`, `rate_limit`, or `usage` errors caused by your own input, or Google outages (`server`). If it
says bug reports are turned off (`NO_BUG_REPORTS` or `GSC_NO_BUG_REPORTS`), don't report and don't work
around it.

## Errors

Every failure exits 1 with JSON on stderr: `{"error", "kind", "status", "reason", "retry_after"}`. Branch on
`kind`: `auth` (ask the user to run `gsc auth login`), `permission` (check `gsc sites list`), `not_found`,
`rate_limit` (wait for `retry_after`), `usage`, `read_only`, `confirmation_required` (ask, then `--yes`),
`server`, `timeout`, `network`.

## Updating gsc

`gsc update --check -o json` reports `update_available`. Install only when the user asks:
`gsc update --yes --no-input`.

Full reference: [references/commands.md](references/commands.md) (or `gsc <command> --help`); login methods:
[references/auth.md](references/auth.md).
