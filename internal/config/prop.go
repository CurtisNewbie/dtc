package config

import "github.com/curtisnewbie/miso/miso"

// misoconfig-section: General Configuration
const (
	// misoconfig-prop: open the frontend page in the browser on startup | true
	PropOpenUrl = "dtc.open-url"
)

// misoconfig-default-start
func init() {
	miso.SetDefProp(PropOpenUrl, true)
}

// misoconfig-default-end
