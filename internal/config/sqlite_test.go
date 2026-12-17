// Seam: config.PrepareSqlite — the sqlite database the app boots with, by path and file creation.
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

func TestPrepareSqliteCreatesDatabaseUnderHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := PrepareSqlite(); err != nil {
		t.Fatalf("PrepareSqlite: %v", err)
	}

	want := filepath.Join(home, ".ticketbox", "ticketbox.db")
	if got := miso.GetPropStr(sqlite.PropSqliteFile); got != want {
		t.Fatalf("sqlite.file = %q, want %q", got, want)
	}

	if err := sqlite.GetDB().Error; err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("database file: %v", err)
	}
}
