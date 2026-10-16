package pack

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
	"time"
)

func TestOpen(t *testing.T) {
	fsys := fstest.MapFS{
		"config.yaml": &fstest.MapFile{Data: []byte(`
name: Kass
blink:
  min: 1s
expressions:
  - { name: idle, image: idle.png, eyes: open, mouth: closed }
  - { name: talk, image: talk.png, eyes: open, mouth: open }
`)},
	}

	p, err := Open(fsys)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if p.Config.Name != "Kass" {
		t.Errorf("name = %q, want Kass", p.Config.Name)
	}
	if got := p.Config.Blink.Min.D(); got != time.Second {
		t.Errorf("blink.min = %v, want 1s", got)
	}
	if p.FS == nil {
		t.Error("FS is nil")
	}
}

func TestOpenMissingConfig(t *testing.T) {
	if _, err := Open(fstest.MapFS{}); err == nil {
		t.Fatal("expected error for missing config.yaml")
	}
}

// TestOpenRepoPack guards the shipped pack/config.yaml against drift.
func TestOpenRepoPack(t *testing.T) {
	const dir = "../../pack"
	if _, err := os.Stat(dir); err != nil {
		t.Skip("pack directory not present")
	}
	p, err := Open(os.DirFS(dir))
	if err != nil {
		t.Fatalf("open repo pack: %v", err)
	}
	if len(p.Config.Expressions) == 0 {
		t.Fatal("repo pack has no expressions")
	}
	for _, e := range p.Config.Expressions {
		if _, err := fs.Stat(p.FS, e.Image); err != nil {
			t.Errorf("expression %q references missing image %q", e.Name, e.Image)
		}
	}
}
