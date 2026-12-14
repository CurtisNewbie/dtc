package static

import (
	"embed"

	"github.com/curtisnewbie/miso/miso"
)

//go:embed static
var staticFs embed.FS

const (
	staticFsPre = "/static"
)

func PrepareWebStaticFs() {
	miso.PrepareWebStaticFs(staticFs, staticFsPre)
}
