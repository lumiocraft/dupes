# Lumio Dupes

[![CI](https://github.com/lumiocraft/lumio-dupes/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/lumio-dupes/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lumiocraft/lumio-dupes?color=555555)](https://github.com/lumiocraft/lumio-dupes/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f.svg)](LICENSE)

Find duplicate files without risking your data. One small program, no install, no network, no dependencies. Windows, macOS and Linux. Free and open source (MIT).

```
lumio-dupes ~/Downloads ~/Pictures
#1  4.2 MB each, 3 copies
    /home/me/Downloads/trip.jpg
    /home/me/Pictures/trip (1).jpg
    /home/me/Pictures/old/trip.jpg
1 groups, 8.4 MB could be freed. 0 paths skipped (unreadable).
```

## Real output

Scan, preview and move, run on a sample folder with three sets of duplicates and one same-size file that is not a duplicate (it is correctly left alone). The text is the tool's real output, set in a styled page for the picture:

![Scan and dry run](assets/scan.png)

![Move to a review folder](assets/move.png)

## Why this exists

Popular duplicate finders (fdupes, czkawka, dupeGuru) are loved because they are fast and exact, and criticised when they are risky or heavy to set up. Lumio Dupes keeps the useful core and makes the safe path the default:

- **Report only by default.** Nothing is changed unless you pass `--move-to`.
- **No delete.** `--move-to DIR` moves extra copies into a folder you can review, after a byte-for-byte re-check, and never overwrites. The copy that stays is the first path in plain alphabetical (byte) order, so you can predict it, and `--dry-run` shows it.
- **`--dry-run`** shows what would move.
- **Exact.** Files are matched by size, then a hash of the first 64 KiB, then a full SHA-256, so same-size files that differ are never grouped.
- **Symlinks are never followed;** unreadable files are listed as skipped, not hidden.

## Use it

```
lumio-dupes [flags] [folder ...]       # default: current folder
  --min-size N        ignore files smaller than N bytes
  --skip-hidden       skip dot files and folders
  --exclude GLOB      skip matching names, repeatable (e.g. --exclude '*.tmp')
  --format text|json|csv
  --move-to DIR       move extra copies into DIR (never deletes)
  --dry-run           with --move-to: only show
  --version
```

## Honest limits

- It finds identical files, not similar images or songs.
- Put the review folder (`--move-to DIR`) outside the folders you scan. Inside, the next scan sees the moved files as duplicates again, and a moved copy can sort ahead of the original and become the one that stays.
- `--move-to` uses a rename, so DIR must be on the same drive; otherwise that file is skipped with a message.
- Tested by unit tests on Linux, Windows and macOS CI (same-size-different files, same-head-different-tail, empty files, hidden, exclude, symlink, byte re-check). Not tested on network drives or with millions of files.

## Build it yourself

Go 1.26.6 or newer. `go test ./... && go build .` Pure Go, no cgo.

## License

MIT, see [LICENSE](LICENSE).

## Verify your download

Each release includes `SHA256SUMS.txt`. Check your ZIP before running it:

```
# Linux / macOS
sha256sum -c SHA256SUMS.txt --ignore-missing
# Windows PowerShell
Get-FileHash .\<zip-name>.zip -Algorithm SHA256
```
