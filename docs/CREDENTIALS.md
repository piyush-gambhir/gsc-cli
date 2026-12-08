# Credentials and configuration

Search Console data belongs to a Google account, so every request needs an OAuth access token; API keys do not
work for this API. This page is the summary. [auth.md](auth.md) has step-by-step setup for every method, the
owner setup for the built-in OAuth client, and troubleshooting.

## Which credential is used

For each command, the first of these that is set wins:

1. `--access-token <token>`
2. `GSC_ACCESS_TOKEN`
3. `--credentials <file>` (any Google credential JSON: service account, authorized user, external account)
4. `GSC_CREDENTIALS`
5. The profile named by `--profile` or `GSC_PROFILE`
6. The current profile (`gsc auth use <name>`)

`gsc` never falls back to ambient Application Default Credentials on its own; ADC is used only by a profile
saved with `--adc`. `gsc auth status` shows which credential is in use from local config only; `--verify` adds
one API call. `gsc doctor` also checks the keychain, scopes, and `PATH` (`--online` adds one API call).

## Auth methods

| Method | Set up with | Stored |
| --- | --- | --- |
| Browser login (default) | `gsc auth login` | Refresh token in the OS keychain |
| Headless browser login | `gsc auth login --no-browser` (paste the redirected URL back) | Same |
| Your own OAuth client | `gsc auth login --client-secret-file client_secret.json`, or `GSC_CLIENT_ID` + `GSC_CLIENT_SECRET` | Refresh token and client secret in the keychain |
| Service account | `gsc auth login --profile ci --service-account key.json` (`--subject user@domain` for domain-wide delegation) | The key file path, not the key |
| Application Default Credentials | `gsc auth login --adc` | Nothing |
| Impersonation | `gsc auth login --adc --impersonate SA_EMAIL` | Nothing |
| Credentials file per command | `--credentials FILE` or `GSC_CREDENTIALS` | Nothing |
| Raw access token | `--access-token` or `GSC_ACCESS_TOKEN` | Nothing; never refreshed |

Browser login listens on `127.0.0.1`, uses PKCE (S256) and a random `state`, and refreshes access tokens
automatically. `--scope readonly` requests `webmasters.readonly` only; the default `full` scope covers every
command. A service account must be added to the property in Search Console (Settings > Users and
permissions). Release builds embed a Google "Desktop app" OAuth client; source builds have none unless you
provide one (see [auth.md](auth.md)).

## Profiles

```bash
gsc auth login --profile work      # each login is a profile
gsc auth list                      # profiles, without secrets (also: gsc config list-profiles)
gsc auth use work                  # switch the default profile (also: gsc config use-profile)
gsc --profile work sites list      # one command against another profile (or GSC_PROFILE)
gsc sites use sc-domain:example.com   # the profile's default property
gsc auth logout                    # delete this profile and its token locally
gsc auth logout --revoke --yes     # also revoke at Google
gsc auth token                     # print the current access token (a secret; blocked by --read-only)
```

Profile selection is `--profile` > `GSC_PROFILE` > the saved current profile. Property selection is
`--site`/`-s` > `GSC_SITE` > the profile's default site. `--revoke` is opt-in because Google revokes the
account's tokens for every client in the OAuth project, signing out other machines that use the same client.

## Where things are stored

| What | Where | Permissions |
| --- | --- | --- |
| Profiles (auth method, account, scopes, key file path, default site) | `~/.config/gsc-cli/config.yaml` (`$XDG_CONFIG_HOME/gsc-cli/`, or `GSC_CONFIG`) | file `0600`, directory `0700`, atomic writes under a lock |
| Refresh tokens, your own client secret | OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service), service `gsc-cli` | keychain ACLs |
| The same with `--insecure-storage` | `secrets.yaml` next to the config file (plaintext) | file `0600`, directory `0700` |
| Update check cache, `report-bug` state | `update-check.json`, `last-failure.json`, `reports.json` in the config directory | `0600` for report files |

The config file never holds tokens or keys. Keychain entries are namespaced by config file: any config path
other than the default gets the service `gsc-cli (<hash>)`. Without a keychain, login stops (and asks first at
a terminal) unless you pass `--insecure-storage` or use `GSC_ACCESS_TOKEN`/`GSC_CREDENTIALS`. Tokens refreshed
under `--read-only` stay in memory.

## Environment variables

| Variable | Meaning |
| --- | --- |
| `GSC_ACCESS_TOKEN` | Raw access token (highest precedence) |
| `GSC_CREDENTIALS` | Google credential JSON file |
| `GSC_CLIENT_ID`, `GSC_CLIENT_SECRET` | Override the built-in OAuth client for logins |
| `GSC_PROFILE` | Profile to use |
| `GSC_SITE` | Default property |
| `GSC_CONFIG` | Config file path |
| `GSC_READ_ONLY` | `1`/`true` blocks every write (cannot be turned off by a flag) |
| `GSC_NO_INPUT` | `1`/`true` never prompts or opens a browser |
| `GSC_QUIET` | `1`/`true` hides informational stderr output |
| `GSC_VERBOSE` | `1`/`true` logs request method, URL, and status (never tokens or bodies) |
| `GSC_NO_UPDATE_NOTIFIER` / `NO_UPDATE_NOTIFIER` | Turn off the daily update notice (also off under `CI`) |
| `GSC_NO_BUG_REPORTS` / `NO_BUG_REPORTS` | Turn off `report-bug` and the recording of failed commands |
| `GOOGLE_APPLICATION_CREDENTIALS` | Read by `--adc` profiles through Application Default Credentials |
