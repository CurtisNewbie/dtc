package server

import (
	"github.com/CurtisNewbie/dtc/internal/config"
	"github.com/CurtisNewbie/dtc/internal/web"
	"os"

	"github.com/CurtisNewbie/dtc/internal/static"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

func init() {

	// default name of the app
	miso.SetDefProp(miso.PropAppName, "dtc")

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

func BootstrapServer() {
	// host static files, try 'http://127.0.0.1:7788/static/miso.html'
	static.PrepareWebStaticFs()

	// declare http endpoints, jobs/tasks, and other components here
	miso.PreServerBootstrap(web.PrepareWebServer)

	// do stuff right after the server has been fully bootstrapped
	miso.PostServerBootstrap()

	// boostrap server
	miso.BootstrapServer(os.Args)
}
