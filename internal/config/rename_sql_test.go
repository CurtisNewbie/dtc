// Seam: scripts/rename-dtc-to-ticketbox.sql applied with the sqlite3 CLI to a schema produced by
// GORM AutoMigrate.
package config_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"gorm.io/gorm"
)

const migrationSQLPath = "../../scripts/rename-dtc-to-ticketbox.sql"

func newRenameFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ticketbox.db")
	db, err := sqlite.NewConn(path, false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	for _, migrate := range []func(*gorm.DB) error{ticket.AutoMigrate, editdraft.AutoMigrate, homeoption.AutoMigrate} {
		if err := migrate(db); err != nil {
			t.Fatalf("AutoMigrate: %v", err)
		}
	}
	stmts := []string{
		`INSERT INTO ticket (record_id, title, home, description, status, followed_remark, done_remark, comments, deleted) VALUES
('t1', 'dtc repo rename to DTC', 'dtc', 'Dtc and dtc in /Users/photon/dev/git/dtc', 'ready', 'followed dtc', 'done Dtc', '[{"content":"dtc note Dtc DTC","time":"2026-01-01T00:00:00Z"}]', 0),
('t2', 'uppercase home', '  DTC  ', 'plain', 'done', '', 'done Dtc', '[]', 0),
('t3', 'Dtc closed', 'Dtc', 'closed desc', 'closed', '', '', '[]', 0),
('t4', 'other-home Dtc text', 'dtc-other', 'nothing here', 'draft', '', '', '[]', 1),
('t5', 'deleted row', 'Dtc.app', 'dtc in deleted row', 'ready', '', '', '[]', 1),
('t6', 'nothing to change', 'other', 'alpha beta', 'ready', '', '', '[]', 0)`,
		`INSERT INTO home_option (record_id, name, name_folded, absolute_path, extra_prompt, deleted) VALUES
('h1', 'dtc', 'dtc', '/Users/photon/dev/git/dtc', 'work on dtc Dtc DTC', 0),
('h2', 'Dtc', 'dtc', '/home/Dtc', 'Dtc prompt', 0),
('h3', 'other-repo', 'other-repo', '/tmp/other', 'no match', 0),
('h4', 'My-DTC', 'my-dtc', '/tmp/My-DTC', 'DTC prompt', 1),
('h5', 'ÉDTC', 'édtc', '/tmp/ÉDTC', 'ÉDTC prompt', 0)`,
		`INSERT INTO ticket_edit (record_id, ticket_record_id, payload, edited_at) VALUES
('e1', 't1', '{"title":"dtc edit Dtc DTC","home":"dtc","description":"path /Users/photon/dev/git/dtc","imageIds":[]}', 1)`,
		`INSERT INTO new_ticket_edit (record_id, payload, edited_at) VALUES
('n1', '{"title":"new dtc Dtc DTC","home":"dtc","description":"desc","status":"draft","imageIds":[]}', 1)`,
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			t.Fatalf("seed fixture: %v", err)
		}
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("sql DB: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close fixture DB: %v", err)
	}
	return path
}

func readMigrationScript(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(migrationSQLPath)
	if err != nil {
		t.Fatalf("read migration script: %v", err)
	}
	return string(data)
}

func execSqliteScript(dbPath string, script string) ([]byte, error) {
	cmd := exec.Command("sqlite3", dbPath)
	cmd.Stdin = strings.NewReader(script)
	return cmd.CombinedOutput()
}

func queryText(t *testing.T, dbPath string, query string) string {
	t.Helper()
	cmd := exec.Command("sqlite3", "-batch", "-noheader", "-list", dbPath, query)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("sqlite3 %q: %v", query, err)
	}
	return strings.TrimRight(string(out), "\n")
}

func schemaSnapshot(t *testing.T, dbPath string) string {
	t.Helper()
	return queryText(t, dbPath, "SELECT type || '|' || name || '|' || coalesce(sql, '') FROM sqlite_master ORDER BY type, name")
}

func dumpSnapshot(t *testing.T, dbPath string) string {
	t.Helper()
	cmd := exec.Command("sqlite3", "-batch", dbPath, ".dump")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("sqlite3 .dump: %v", err)
	}
	return string(out)
}

func checkEq(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %q, want %q", name, got, want)
	}
}

func assertMigrationScriptShape(t *testing.T, script string) {
	t.Helper()
	bail, beginLine, begin, commit := -1, -1, 0, 0
	for i, line := range strings.Split(script, "\n") {
		switch strings.TrimSpace(line) {
		case ".bail on":
			if bail < 0 {
				bail = i
			}
		case "BEGIN;":
			if beginLine < 0 {
				beginLine = i
			}
			begin++
		case "COMMIT;":
			commit++
		}
	}
	if bail < 0 || beginLine < 0 || bail > beginLine {
		t.Fatal("script must enable .bail on before BEGIN;")
	}
	if begin != 1 || commit != 1 {
		t.Fatalf("script has BEGIN=%d COMMIT=%d, want one of each", begin, commit)
	}
}

func TestRenameDtcToTicketboxSQLMigration(t *testing.T) {
	script := readMigrationScript(t)
	assertMigrationScriptShape(t, script)
	dbPath := newRenameFixture(t)
	schemaBefore := schemaSnapshot(t, dbPath)

	if out, err := execSqliteScript(dbPath, "PRAGMA case_sensitive_like = ON;\n"+script); err != nil {
		t.Fatalf("run migration script: %v: %s", err, out)
	}

	if schemaAfter := schemaSnapshot(t, dbPath); schemaAfter != schemaBefore {
		t.Fatalf("schema changed:\nbefore:\n%s\nafter:\n%s", schemaBefore, schemaAfter)
	}

	checks := []struct {
		name  string
		query string
		want  string
	}{
		{"t1 title", "SELECT title FROM ticket WHERE record_id='t1'", "ticketbox repo rename to TICKETBOX"},
		{"t1 home", "SELECT home FROM ticket WHERE record_id='t1'", "ticketbox"},
		{"t1 description", "SELECT description FROM ticket WHERE record_id='t1'", "Ticketbox and ticketbox in /Users/photon/dev/git/ticketbox"},
		{"t1 followed_remark", "SELECT followed_remark FROM ticket WHERE record_id='t1'", "followed ticketbox"},
		{"t1 done_remark", "SELECT done_remark FROM ticket WHERE record_id='t1'", "done Ticketbox"},
		{"t1 comments", "SELECT comments FROM ticket WHERE record_id='t1'", `[{"content":"ticketbox note Ticketbox TICKETBOX","time":"2026-01-01T00:00:00Z"}]`},

		{"t2 trimmed uppercase home", "SELECT home FROM ticket WHERE record_id='t2'", "ticketbox"},
		{"t2 title untouched", "SELECT title FROM ticket WHERE record_id='t2'", "uppercase home"},
		{"t2 description untouched", "SELECT description FROM ticket WHERE record_id='t2'", "plain"},
		{"t2 done_remark", "SELECT done_remark FROM ticket WHERE record_id='t2'", "done Ticketbox"},

		{"t3 closed home", "SELECT home FROM ticket WHERE record_id='t3'", "ticketbox"},
		{"t3 closed title", "SELECT title FROM ticket WHERE record_id='t3'", "Ticketbox closed"},

		{"t4 non-exact home untouched", "SELECT home FROM ticket WHERE record_id='t4'", "dtc-other"},
		{"t4 deleted title", "SELECT title FROM ticket WHERE record_id='t4'", "other-home Ticketbox text"},

		{"t5 Dtc.app home untouched", "SELECT home FROM ticket WHERE record_id='t5'", "Dtc.app"},
		{"t5 deleted description", "SELECT description FROM ticket WHERE record_id='t5'", "ticketbox in deleted row"},

		{"t6 untouched title", "SELECT title FROM ticket WHERE record_id='t6'", "nothing to change"},
		{"t6 untouched description", "SELECT description FROM ticket WHERE record_id='t6'", "alpha beta"},
		{"t6 untouched home", "SELECT home FROM ticket WHERE record_id='t6'", "other"},

		{"h1 name", "SELECT name FROM home_option WHERE record_id='h1'", "ticketbox"},
		{"h1 name_folded", "SELECT name_folded FROM home_option WHERE record_id='h1'", "ticketbox"},
		{"h1 absolute_path", "SELECT absolute_path FROM home_option WHERE record_id='h1'", "/Users/photon/dev/git/ticketbox"},
		{"h1 extra_prompt", "SELECT extra_prompt FROM home_option WHERE record_id='h1'", "work on ticketbox Ticketbox TICKETBOX"},

		{"h2 name", "SELECT name FROM home_option WHERE record_id='h2'", "Ticketbox"},
		{"h2 name_folded", "SELECT name_folded FROM home_option WHERE record_id='h2'", "ticketbox"},
		{"h2 absolute_path", "SELECT absolute_path FROM home_option WHERE record_id='h2'", "/home/Ticketbox"},
		{"h2 extra_prompt", "SELECT extra_prompt FROM home_option WHERE record_id='h2'", "Ticketbox prompt"},

		{"h3 untouched name", "SELECT name FROM home_option WHERE record_id='h3'", "other-repo"},
		{"h3 untouched path", "SELECT absolute_path FROM home_option WHERE record_id='h3'", "/tmp/other"},
		{"h3 untouched prompt", "SELECT extra_prompt FROM home_option WHERE record_id='h3'", "no match"},

		{"h4 deleted name", "SELECT name FROM home_option WHERE record_id='h4'", "My-TICKETBOX"},
		{"h4 deleted name_folded", "SELECT name_folded FROM home_option WHERE record_id='h4'", "my-ticketbox"},
		{"h4 deleted absolute_path", "SELECT absolute_path FROM home_option WHERE record_id='h4'", "/tmp/My-TICKETBOX"},
		{"h4 deleted extra_prompt", "SELECT extra_prompt FROM home_option WHERE record_id='h4'", "TICKETBOX prompt"},

		{"h5 non-ASCII name", "SELECT name FROM home_option WHERE record_id='h5'", "ÉTICKETBOX"},
		{"h5 non-ASCII name_folded", "SELECT name_folded FROM home_option WHERE record_id='h5'", "éticketbox"},
		{"h5 non-ASCII absolute_path", "SELECT absolute_path FROM home_option WHERE record_id='h5'", "/tmp/ÉTICKETBOX"},
		{"h5 non-ASCII extra_prompt", "SELECT extra_prompt FROM home_option WHERE record_id='h5'", "ÉTICKETBOX prompt"},

		{"ticket_edit payload", "SELECT payload FROM ticket_edit WHERE record_id='e1'", `{"title":"ticketbox edit Ticketbox TICKETBOX","home":"ticketbox","description":"path /Users/photon/dev/git/ticketbox","imageIds":[]}`},
		{"new_ticket_edit payload", "SELECT payload FROM new_ticket_edit WHERE record_id='n1'", `{"title":"new ticketbox Ticketbox TICKETBOX","home":"ticketbox","description":"desc","status":"draft","imageIds":[]}`},
	}
	for _, c := range checks {
		checkEq(t, c.name, queryText(t, dbPath, c.query), c.want)
	}

	h5Name := queryText(t, dbPath, "SELECT name FROM home_option WHERE record_id='h5'")
	h5Folded := queryText(t, dbPath, "SELECT name_folded FROM home_option WHERE record_id='h5'")
	if strings.ToLower(h5Name) != h5Folded {
		t.Fatalf("h5 name_folded = %q, want Go lower of %q", h5Folded, h5Name)
	}

	afterOnce := dumpSnapshot(t, dbPath)
	if out, err := execSqliteScript(dbPath, "PRAGMA case_sensitive_like = ON;\n"+script); err != nil {
		t.Fatalf("run migration script second time: %v: %s", err, out)
	}
	if afterTwice := dumpSnapshot(t, dbPath); afterTwice != afterOnce {
		t.Fatal("second run changed the database (not idempotent)")
	}
}

func TestRenameDtcToTicketboxSQLRollsBackOnError(t *testing.T) {
	script := readMigrationScript(t)
	dbPath := newRenameFixture(t)
	before := dumpSnapshot(t, dbPath)

	variant := strings.Replace(script, "COMMIT;", "UPDATE no_such_table SET x = 1;\nCOMMIT;", 1)
	if variant == script {
		t.Fatal("could not inject failing statement before COMMIT;")
	}
	out, err := execSqliteScript(dbPath, variant)
	if err == nil {
		t.Fatalf("failing statement variant exited 0, want nonzero: %s", out)
	}
	if after := dumpSnapshot(t, dbPath); after != before {
		t.Fatal("failing statement variant committed partial updates; DB changed")
	}
}
