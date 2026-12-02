# Dupes

[![CI](https://github.com/lumiocraft/dupes/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/dupes/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lumiocraft/dupes?color=555555)](https://github.com/lumiocraft/dupes/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f.svg)](LICENSE)

Find duplicate files without risking your data. One small program, no install, no network, no dependencies. Windows, macOS and Linux. Free and open source (MIT).

```
dupes ~/Downloads ~/Pictures
#1  4.2 MB each, 3 copies
    /home/me/Downloads/trip.jpg
    /home/me/Pictures/trip (1).jpg
    /home/me/Pictures/old/trip.jpg
1 groups, 8.4 MB could be freed. 0 paths skipped (unreadable).
```

## Real output

Scan, preview and move, run on a sample folder with two sets of duplicates and one same-size file that is not a duplicate (it is correctly left alone). The text is the tool's real output, set in a styled page for the picture:

**1. Input.** A sample folder with two sets of copies and one decoy: same size as another file, one byte different.

![Input: the sample folder](assets/1-input.png)

**2. Run.** Scan, then preview a move.

![Run: scan and dry run](assets/2-run.png)

**3. Result.** Extra copies moved into `review/`, nothing deleted, the decoy untouched.

![Result: files after the move](assets/3-result.png)

## Why this exists

Popular duplicate finders (fdupes, czkawka, dupeGuru) are loved because they are fast and exact, and criticised when they are risky or heavy to set up. Dupes keeps the useful core and makes the safe path the default:

- **Report only by default.** Nothing is changed unless you pass `--move-to`.
- **No delete.** `--move-to DIR` moves extra copies into a folder you can review, after a byte-for-byte re-check, and never overwrites. The copy that stays is the one with the shortest file name (so `trip.jpg` stays and `trip (1).jpg` moves), then the oldest modification time, then the first path in byte order.
- **`--dry-run`** shows what would move.
- **Exact.** Files are matched by size, then a hash of the first 64 KiB, then a full SHA-256, so same-size files that differ are never grouped.
- **Symlinks are never followed;** unreadable files are listed as skipped, not hidden.

## Use it

```
dupes [flags] [folder ...]       # default: current folder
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
- The `--move-to` folder is skipped during the scan it belongs to. A later plain scan of the parent folder still sees the moved files, so keep the review folder outside the folders you scan if you want clean results.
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

---

Made by Lumiocraft - https://github.com/lumiocraft
