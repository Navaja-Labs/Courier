package usbenv

import (
	"errors"
	"os"
	"path/filepath"
)

const dataDirectory = ".courier"

type Layout struct {
	Root       string
	DataDir    string
	Database   string
	VaultDir   string
	WebDir     string
	TempDir    string
	ReposDir   string
	Snapshots  string
}

// ResolveRoot returns an explicitly supplied root or the directory containing
// the running executable. Resolving symlinks makes Linux launchers predictable.
func ResolveRoot(explicit string) (string, error) {
	root := explicit
	if root == "" {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		exe, err = filepath.EvalSymlinks(exe)
		if err != nil {
			return "", err
		}
		root = filepath.Dir(exe)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("USB root is not a directory")
	}
	return filepath.Clean(abs), nil
}

// EnsureLayout creates only directories below the selected portable root.
func EnsureLayout(root string) (Layout, error) {
	data := filepath.Join(root, dataDirectory)
	l := Layout{
		Root: root, DataDir: data,
		Database: filepath.Join(data, "courier.db"),
		VaultDir: filepath.Join(data, "vault"),
		WebDir: filepath.Join(data, "web"),
		TempDir: filepath.Join(data, "temporary"),
		ReposDir: filepath.Join(data, "repositories"),
		Snapshots: filepath.Join(data, "snapshots"),
	}
	for _, dir := range []string{data, l.VaultDir, l.WebDir, l.TempDir, l.ReposDir, l.Snapshots} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return Layout{}, err
		}
	}
	return l, nil
}
