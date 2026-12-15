package server

import (
	"fmt"
	"os"
	"time"

	"github.com/CurtisNewbie/dtc/internal/config"
	"github.com/CurtisNewbie/dtc/internal/editdraft"
	"github.com/CurtisNewbie/dtc/internal/homeoption"
	"github.com/CurtisNewbie/dtc/internal/static"
	"github.com/CurtisNewbie/dtc/internal/ticket"
	"github.com/CurtisNewbie/dtc/internal/web"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/cli"
)

func init() {

	// default name of the app
	miso.SetDefProp(miso.PropAppName, "dtc")

	// ticket is the only table with the audit columns; the hooks write created_by/updated_by and
	// trace_id, and must be registered before miso bootstraps
	onlyTicket := func(table string) bool { return table == ticket.TableTicket }
	dbquery.PrepareCreateModelHook(onlyTicket)
	dbquery.PrepareUpdateModelHook(onlyTicket)

	// apply the ticket, edit and home option table schemas once the sqlite component is connected
	miso.RegisterBootstrapCallback(miso.ComponentBootstrap{
		Name: "Bootstrap Ticket Table",
		Bootstrap: func(rail miso.Rail) error {
			if err := ticket.AutoMigrate(sqlite.GetDB()); err != nil {
				return err
			}
			if err := editdraft.AutoMigrate(sqlite.GetDB()); err != nil {
				return err
			}
			return homeoption.AutoMigrate(sqlite.GetDB())
		},
		Condition: func(rail miso.Rail) (bool, error) {
			return miso.GetPropStr(sqlite.PropSqliteFile) != "", nil
		},
		Order: miso.BootstrapOrderL1 + 1,
	})

	// locate the sqlite database before the sqlite component bootstraps
	miso.PreServerBootstrap(func(rail miso.Rail) error {
		if err := config.PrepareSqlite(); err != nil {
			return err
		}
		rail.Infof("SQLite database: %v", miso.GetPropStr(sqlite.PropSqliteFile))
		return nil
	})

	// log app's name on startup
	miso.PreServerBootstrap(func(rail miso.Rail) error {
		rail.Infof("%v version: %v", miso.GetPropStr(miso.PropAppName), Version)
		return nil
	})
}

// BootstrapServer starts the app. embeddedConf is the bundled conf.yml; it is loaded as the base
// configuration, then miso reads conf.yml (if present), environment variables and cli args, which
// all override it.
func BootstrapServer(embeddedConf string) {
	// load the bundled config first: it does not mark the config as loaded, so miso still merges
	// the file, environment and cli args on top of it
	if embeddedConf != "" {
		if err := miso.App().Config().LoadConfigFromStr(embeddedConf); err != nil {
			miso.EmptyRail().Fatalf("failed to load embedded conf.yml, %v", err)
		}
	}

	// host static files, the UI is served at '/'
	static.PrepareWebStaticFs()

	// declare http endpoints, jobs/tasks, and other components here
	if err := miso.ScheduleCron(miso.Job{
		Name:       "SweepUnsavedEdits",
		Cron:       miso.CronExprEveryXHour(1),
		LogJobExec: true,
		Run: func(rail miso.Rail) error {
			return editdraft.Sweep(rail, sqlite.GetDB(), time.Now().UnixMilli())
		},
	}); err != nil {
		miso.EmptyRail().Fatalf("failed to schedule unsaved edit sweep, %v", err)
	}
	miso.PreServerBootstrap(web.PrepareWebServer)

	// open the frontend page once the server is up
	miso.PostServerBootstrap(func(rail miso.Rail) error {
		if !miso.GetPropBool(config.PropOpenUrl) {
			return nil
		}
		url := fmt.Sprintf("http://%v:%v", miso.GetPropStr(miso.PropServerHost), miso.GetPropInt(miso.PropServerActualPort))
		time.Sleep(time.Second)
		rail.Infof("Opening %v", url)
		if err := cli.TermOpenUrl(url); err != nil {
			rail.Warnf("Failed to open %v: %v", url, err)
		}
		return nil
	})

	miso.BootstrapServer(os.Args)
}
