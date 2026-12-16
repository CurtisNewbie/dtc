package config

import "github.com/curtisnewbie/miso/miso"

// misoconfig-section: General Configuration
const (
	// misoconfig-prop: open the frontend page in the browser on startup | false
	PropOpenUrl = "dtc.open-url"
)

// misoconfig-default-start
func init() {
	miso.SetDefProp(PropOpenUrl, false)
}

// misoconfig-default-end
