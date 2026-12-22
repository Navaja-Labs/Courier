package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCreatesPortableDatabaseAndSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".courier", "courier.db")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	count, err := db.QueueCount()
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("initial queue count = %d, want 0", count)
	}
}
