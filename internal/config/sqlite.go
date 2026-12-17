package config

import (
	"os"
	"path/filepath"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

// PrepareSqlite points the sqlite middleware at ~/.ticketbox/ticketbox.db, creating its directory.
func PrepareSqlite() error {
	file, err := SqlitePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return errs.Wrapf(err, "failed to create sqlite dir: %v", filepath.Dir(file))
	}
	miso.SetProp(sqlite.PropSqliteFile, file)
	return nil
}

// SqlitePath returns the sqlite database file: <home>/.ticketbox/ticketbox.db
func SqlitePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", errs.Wrap(err)
	}
	return filepath.Join(home, ".ticketbox", "ticketbox.db"), nil
}
