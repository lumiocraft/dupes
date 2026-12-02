// Package dupes finds byte-identical files. It never deletes anything.
package dupes

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Group is a set of identical files.
type Group struct {
	Size  int64    `json:"size"`
	Hash  string   `json:"sha256"`
	Files []string `json:"files"`
}

// Options controls a scan.
type Options struct {
	MinSize    int64    // ignore files smaller than this
	SkipHidden bool     // skip dot files and folders
	Exclude    []string // glob patterns matched against the base name
	SkipDir    string   // folder never scanned, for example the --move-to review folder
}

// Scan walks roots and returns groups of identical files, biggest waste first.
// Symlinks are never followed. Unreadable files are reported in skipped.
func Scan(roots []string, o Options) (groups []Group, skipped []string, err error) {
	bySize := map[int64][]string{}
	seen := map[string]bool{}
	skipDir := ""
	if o.SkipDir != "" {
		skipDir, _ = filepath.Abs(o.SkipDir)
	}
	for _, root := range roots {
		root, err = filepath.Abs(root)
		if err != nil {
			return nil, nil, err
		}
		werr := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				skipped = append(skipped, p)
				return nil
			}
			if skipDir != "" && d.IsDir() && p == skipDir {
				return fs.SkipDir
			}
			name := d.Name()
			if p != root && o.SkipHidden && len(name) > 1 && name[0] == '.' {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			for _, g := range o.Exclude {
				if ok, _ := filepath.Match(g, name); ok {
					if d.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
			}
			if !d.Type().IsRegular() || seen[p] {
				return nil
			}
			info, e := d.Info()
			if e != nil {
				skipped = append(skipped, p)
				return nil
			}
			if info.Size() < o.MinSize || info.Size() == 0 {
				return nil
			}
			seen[p] = true
			bySize[info.Size()] = append(bySize[info.Size()], p)
			return nil
		})
		if werr != nil {
			return nil, skipped, werr
		}
	}
	for size, files := range bySize {
		if len(files) < 2 {
			continue
		}
		// cheap pass: hash the first 64 KiB, then fully hash only the survivors
		byHead := map[string][]string{}
		for _, f := range files {
			h, e := hashFile(f, 64<<10)
			if e != nil {
				skipped = append(skipped, f)
				continue
			}
			byHead[h] = append(byHead[h], f)
		}
		for _, cand := range byHead {
			if len(cand) < 2 {
				continue
			}
			byFull := map[string][]string{}
			for _, f := range cand {
				h, e := hashFile(f, -1)
				if e != nil {
					skipped = append(skipped, f)
					continue
				}
				byFull[h] = append(byFull[h], f)
			}
			for h, fs := range byFull {
				if len(fs) < 2 {
					continue
				}
				sortKeepFirst(fs)
				groups = append(groups, Group{Size: size, Hash: h, Files: fs})
			}
		}
	}
	sort.Slice(groups, func(i, j int) bool {
		wi := groups[i].Size * int64(len(groups[i].Files)-1)
		wj := groups[j].Size * int64(len(groups[j].Files)-1)
		if wi != wj {
			return wi > wj
		}
		return groups[i].Files[0] < groups[j].Files[0]
	})
	sort.Strings(skipped)
	return groups, skipped, nil
}

// sortKeepFirst orders a group so the file that stays comes first: the shortest
// file name (so "trip.jpg" beats "trip (1).jpg"), then the oldest modification
// time, then the path in byte order so the result is always predictable.
func sortKeepFirst(fs []string) {
	mt := map[string]int64{}
	for _, f := range fs {
		if st, err := os.Stat(f); err == nil {
			mt[f] = st.ModTime().UnixNano()
		}
	}
	sort.Slice(fs, func(i, j int) bool {
		bi, bj := len(filepath.Base(fs[i])), len(filepath.Base(fs[j]))
		if bi != bj {
			return bi < bj
		}
		if mt[fs[i]] != mt[fs[j]] {
			return mt[fs[i]] < mt[fs[j]]
		}
		return fs[i] < fs[j]
	})
}

func hashFile(p string, limit int64) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	var r io.Reader = f
	if limit >= 0 {
		r = io.LimitReader(f, limit)
	}
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Same double-checks two files byte for byte (used before any move).
func Same(a, b string) (bool, error) {
	fa, err := os.Open(a)
	if err != nil {
		return false, err
	}
	defer fa.Close()
	fb, err := os.Open(b)
	if err != nil {
		return false, err
	}
	defer fb.Close()
	ba, bb := make([]byte, 1<<16), make([]byte, 1<<16)
	for {
		na, ea := io.ReadFull(fa, ba)
		nb, eb := io.ReadFull(fb, bb)
		if na != nb || !bytes.Equal(ba[:na], bb[:nb]) {
			return false, nil
		}
		if ea != nil || eb != nil {
			return ea == eb || (ea != nil && eb != nil), nil
		}
	}
}

// Waste is the bytes you would get back by keeping one file per group.
func Waste(gs []Group) int64 {
	var t int64
	for _, g := range gs {
		t += g.Size * int64(len(g.Files)-1)
	}
	return t
}
