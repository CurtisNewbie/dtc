package server

import (
	"fmt"
	"os"
	"time"

	"github.com/CurtisNewbie/dtc/internal/config"
	"github.com/CurtisNewbie/dtc/internal/static"
	"github.com/CurtisNewbie/dtc/internal/web"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/cli"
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
	// host static files, the UI is served at '/'
	static.PrepareWebStaticFs()

	// declare http endpoints, jobs/tasks, and other components here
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

	// boostrap server
	miso.BootstrapServer(os.Args)
}
