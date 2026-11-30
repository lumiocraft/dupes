# Changelog

## 1.0.0

- First release: find byte-identical files by size, then a 64 KiB head hash, then a full SHA-256.
- Text, JSON and CSV reports. Biggest waste first.
- Optional `--move-to` (never deletes, never overwrites, re-checks bytes first) and `--dry-run`.
