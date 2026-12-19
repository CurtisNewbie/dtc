package config

import (
	"os"
	"strings"

	"github.com/curtisnewbie/miso/miso"
)

// misoconfig-section: General Configuration
const (
	// misoconfig-prop: open the frontend page in the browser on startup | false
	PropOpenUrl = "ticketbox.open-url"
	// misoconfig-prop: origin used in Remote tab QR links, empty auto-detects LAN IPv4 origins | ""
	PropRemoteBaseUrl = "ticketbox.remote.base-url"
)

const (
	envOpenUrl       = "MISO_TICKETBOX_OPEN_URL"
	envRemoteBaseUrl = "MISO_TICKETBOX_REMOTE_BASE_URL"
)

// misoconfig-default-start
func init() {
	miso.SetDefProp(PropOpenUrl, false)
	miso.SetDefProp(PropRemoteBaseUrl, "")
	// miso maps single underscores in MISO_* env names to dots; accept this override as well.
	miso.RegisterConfigLoader(func(rail miso.Rail) error {
		if v, ok := os.LookupEnv(envOpenUrl); ok && strings.TrimSpace(v) != "" {
			miso.SetProp(PropOpenUrl, v)
			rail.Infof("Overwrote config: '%v', source: Environment Variable %s", PropOpenUrl, envOpenUrl)
		}
		if v, ok := os.LookupEnv(envRemoteBaseUrl); ok && strings.TrimSpace(v) != "" {
			miso.SetProp(PropRemoteBaseUrl, v)
			rail.Infof("Overwrote config: '%v', source: Environment Variable %s", PropRemoteBaseUrl, envRemoteBaseUrl)
		}
		return nil
	})
}

// misoconfig-default-end
