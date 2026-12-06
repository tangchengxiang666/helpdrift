# Changelog

All notable changes to helpdrift are documented in this file.

The format is based on Keep a Changelog, and this project uses semantic versioning.

## 0.1.0 - 2026-12-06

### Added

- `helpdrift check` compares subcommands and flags in Markdown with the `--help` text of a real CLI binary.
- Comparison covers the root command and one level of subcommands.
- Text and JSON reports.
- An ignore file for flags and subcommands that should not count as drift.
- Exit status 1 when drift is found, so the command can fail a CI job.
- GitHub Actions runs the tests and checks this repository's own binary against its READMEs.
