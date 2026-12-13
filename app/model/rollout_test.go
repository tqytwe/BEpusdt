package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStandbyRequiresExistingSQLite(t *testing.T) {
	t.Setenv("ROLLOUT_ACTIVE_FILE", filepath.Join(t.TempDir(), "active"))
	db := filepath.Join(t.TempDir(), "orders.db")
	if err := Init(db, ""); err == nil {
		t.Fatal("created an empty order database")
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatal("created database file")
	}
}
