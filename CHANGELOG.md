# Changelog

## 1.0.2 - 2026-12-03

Release re-cut so the download file names match the product name. No code change from the previous version.

## 1.0.1 - 2026-12-01

Docs and images only. The program logic is unchanged; only the version string in main.go moves to 1.0.1.

- README images re-rendered on a warm charcoal page with a green prompt, no glow or blue. The text in them is the real output of this version on a sample folder (the same sample as before: three duplicate sets and one same-size file that is not a duplicate), copied from the terminal into a styled page and captured with headless Chrome.

## 1.0.0

- First release: find byte-identical files by size, then a 64 KiB head hash, then a full SHA-256.
- Text, JSON and CSV reports. Biggest waste first.
- Optional `--move-to` (never deletes, never overwrites, re-checks bytes first) and `--dry-run`.
