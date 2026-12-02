package dupes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func w(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindsIdenticalNotSameSizeDifferent(t *testing.T) {
	d := t.TempDir()
	w(t, d+"/a.txt", "hello world")
	w(t, d+"/sub/b.txt", "hello world")
	w(t, d+"/sub/c.txt", "hello w0rld") // same size, different bytes
	big := strings.Repeat("x", 200000)
	w(t, d+"/big1", big+"1")
	w(t, d+"/big2", big+"2") // same head, different tail
	w(t, d+"/big3", big+"1")
	g, _, err := Scan([]string{d}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 2 {
		t.Fatalf("want 2 groups, got %d: %+v", len(g), g)
	}
	if g[0].Size < g[1].Size {
		t.Fatal("groups should be biggest waste first")
	}
	if Waste(g) != 200001+11 {
		t.Fatalf("waste %d", Waste(g))
	}
}

func TestEmptyHiddenExcludeAndSymlink(t *testing.T) {
	d := t.TempDir()
	w(t, d+"/e1", "")
	w(t, d+"/e2", "")
	w(t, d+"/.h/x", "same")
	w(t, d+"/y", "same")
	w(t, d+"/skip.log", "same")
	_ = os.Symlink(d+"/y", d+"/link")
	g, _, _ := Scan([]string{d}, Options{SkipHidden: true, Exclude: []string{"*.log"}})
	if len(g) != 0 {
		t.Fatalf("expected none, got %+v", g)
	}
	g, _, _ = Scan([]string{d}, Options{})
	if len(g) != 1 || len(g[0].Files) != 3 {
		t.Fatalf("expected one group of 3 (x,y,skip.log) without link, got %+v", g)
	}
}

func TestSame(t *testing.T) {
	d := t.TempDir()
	w(t, d+"/a", "abc")
	w(t, d+"/b", "abc")
	w(t, d+"/c", "abd")
	if ok, _ := Same(d+"/a", d+"/b"); !ok {
		t.Fatal("a,b same")
	}
	if ok, _ := Same(d+"/a", d+"/c"); ok {
		t.Fatal("a,c differ")
	}
}

func TestSkipDirIsNotScanned(t *testing.T) {
	d := t.TempDir()
	w(t, d+"/a.txt", "same bytes")
	w(t, d+"/b.txt", "same bytes")
	w(t, d+"/review/g001-1-b.txt", "same bytes")
	g, _, err := Scan([]string{d}, Options{SkipDir: d + "/review"})
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 1 || len(g[0].Files) != 2 {
		t.Fatalf("want one group of 2 files, got %+v", g)
	}
}

func TestKeepsShortestNameThenOldest(t *testing.T) {
	d := t.TempDir()
	w(t, d+"/a/trip (1).jpg", "same bytes here")
	w(t, d+"/b/trip.jpg", "same bytes here")
	w(t, d+"/c/trip.jpg", "same bytes here")
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(d+"/c/trip.jpg", old, old); err != nil {
		t.Fatal(err)
	}
	g, _, err := Scan([]string{d}, Options{})
	if err != nil || len(g) != 1 || len(g[0].Files) != 3 {
		t.Fatal(err, g)
	}
	if g[0].Files[0] != filepath.Join(d, "c", "trip.jpg") {
		t.Fatalf("keeper should be the oldest short name, got %v", g[0].Files)
	}
	if g[0].Files[2] != filepath.Join(d, "a", "trip (1).jpg") {
		t.Fatalf("the (1) copy should come last, got %v", g[0].Files)
	}
}
