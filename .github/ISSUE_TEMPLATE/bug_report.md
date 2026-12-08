---
name: Bug report
about: Report an issue with the gsc CLI
title: ''
labels: bug
assignees: ''
---

<!-- Quickest: run `gsc report-bug -t "what broke"`. It attaches the last failed
command and error with property URLs, tokens, and other private values removed, and files this for you. -->

## What happened?

Describe expected and actual behavior.

## Reproduction

Provide the command and redacted output (add `-v` for request lines; they never include tokens). Never include
tokens, service account keys, config or secrets files, or private Search Console data.

## Environment

- `gsc version -o json`:
- OS and architecture:
- Auth method (browser login, service account, ADC, access token):

## Additional context

If an API request failed, include the HTTP status and reason, and whether the same report works in Search Console.
