// Package pack loads a Goppet "pack": a directory containing config.yaml and
// the expression images. A pack can be embedded into the binary (see main) or
// read from disk at runtime.
package pack

import (
	"fmt"
	"io/fs"

	"gopkg.in/yaml.v3"

	"goppet/internal/config"
)

// ConfigFile is the name of the configuration file inside a pack.
const ConfigFile = "config.yaml"

// Pack is a loaded pack: its configuration plus a filesystem rooted at the
// pack directory (used to load images).
type Pack struct {
	Config config.Config
	FS     fs.FS
}

// Open reads config.yaml from the given filesystem (rooted at the pack
// directory) and validates it.
func Open(fsys fs.FS) (*Pack, error) {
	data, err := fs.ReadFile(fsys, ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("pack: read %s: %w", ConfigFile, err)
	}

	cfg := config.Default()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("pack: parse %s: %w", ConfigFile, err)
	}
	cfg.ApplyDefaults()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &Pack{Config: cfg, FS: fsys}, nil
}
