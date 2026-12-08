# Security policy

Security fixes target the latest release. Update before reporting a potential issue.

Please report vulnerabilities privately using [GitHub private vulnerability reporting](https://github.com/piyush-gambhir/gsc-cli/security/advisories/new).
Do not include real tokens, service account keys, or Search Console data in a public issue.

How credentials are handled:

- Refresh tokens are stored in the OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret
  Service). A plaintext file (mode 0600) is used only when a login explicitly passes `--insecure-storage`.
- Service account keys are never copied; profiles store the key file path.
- Tokens, authorization codes, and client secrets are redacted from errors and never written to verbose logs.
  `gsc auth token` prints a token only because it is asked to.
- Browser login uses a loopback listener on 127.0.0.1, PKCE (S256), and a random `state`.
- HTTP redirects are never followed with credentials attached.
- The built-in OAuth client is a Google "Desktop app" client whose secret Google does not treat as
  confidential; it is injected at release time and never committed.

Remote writes (`sites add/remove`, `sitemaps submit/delete`, and non-read `gsc api` calls) are blocked by
`--read-only`, as are local credential changes and self-update. `gsc update` replaces the local executable
after SHA-256 checksum verification, extracting only the `gsc` (or `gsc.exe`) regular file from the archive; a
failed update leaves the old binary in place.

`gsc report-bug` files public GitHub issues, only when run. Before anything leaves the machine it masks
every command argument and removes the typed values, tokens, emails, URLs (property URLs included), hosts,
IPs, ids, long numbers, names, and bracketed and quoted text from the error text and from the title and
description; only the version, OS, and auth method name are added. `NO_BUG_REPORTS=1` or
`GSC_NO_BUG_REPORTS=1` turns reporting off entirely. Its
local state (`last-failure.json`, `reports.json`) is written with mode 0600 in the config directory.

In an interactive terminal, `gsc` reads the latest release from the github.com release page at most once a
day (an anonymous request with no account or usage data; not the GitHub API) to print an update notice.
The automatic check never runs when stderr is not a terminal or `CI` is set, and `GSC_NO_UPDATE_NOTIFIER=1`,
`NO_UPDATE_NOTIFIER=1`, or `--quiet` turns it off; `gsc update` and `gsc update --check` contact GitHub only
when you run them, using the same page and github.com release downloads. The result is cached in
`update-check.json` in the config directory.

Releases are immutable once published and include SBOMs and signed build-provenance attestations; verify an
archive with `gh attestation verify <archive> --repo piyush-gambhir/gsc-cli`. `gsc update` and `install.sh`
also check SHA-256 checksums.

Google controls the upstream APIs. Report Google service vulnerabilities through Google's programs.

## Reviewed scanner findings

Reviewed on 2026-10-29. These exceptions describe the current code and maintainer model.
Reassess them when authentication, transports, maintainers, or deployment boundaries change.

- **Code-Review and Branch-Protection:** this is a solo-maintained project. Pull requests and
  required automated checks provide the merge gate; there is no independent human approver.
  An automated or AI review is useful but is not independent human review. Zero required
  human approvals is an accepted limitation, not a claim that this Scorecard check is satisfied.
- **Maintained:** the initial assessment covered a newly created repository with a short
  activity history. Reassess commit and issue activity over time; age alone does not
  establish maintenance.
- **CII-Best-Practices:** an OpenSSF Best Practices badge is optional assurance work.
  Its absence is not a demonstrated application vulnerability.
