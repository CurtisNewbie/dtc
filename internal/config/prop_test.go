// Seam: config props and defaults — ticketbox.open-url default value, explicit override and MISO_TICKETBOX_OPEN_URL env override through miso props.
package config

import (
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func TestOpenUrlDefaultsFalse(t *testing.T) {
	if PropOpenUrl != "ticketbox.open-url" {
		t.Fatalf("PropOpenUrl = %q, want %q", PropOpenUrl, "ticketbox.open-url")
	}
	if miso.GetPropBool(PropOpenUrl) {
		t.Fatalf("%s default = true, want false", PropOpenUrl)
	}
}

func TestOpenUrlExplicitTrue(t *testing.T) {
	prev := miso.GetPropBool(PropOpenUrl)
	miso.SetProp(PropOpenUrl, true)
	t.Cleanup(func() { miso.SetProp(PropOpenUrl, prev) })
	if !miso.GetPropBool(PropOpenUrl) {
		t.Fatalf("ticketbox.open-url explicit true = false, want true")
	}
}

func TestOpenUrlEnvOverride(t *testing.T) {
	t.Setenv("MISO_TICKETBOX_OPEN_URL", "true")
	baseUrl := "http://192.168.1.20:7788"
	t.Setenv("MISO_TICKETBOX_REMOTE_BASE_URL", baseUrl)
	prev := miso.GetPropBool(PropOpenUrl)
	prevBaseUrl := miso.GetPropStr(PropRemoteBaseUrl)
	t.Cleanup(func() {
		miso.SetProp(PropOpenUrl, prev)
		miso.SetProp(PropRemoteBaseUrl, prevBaseUrl)
	})
	miso.PrepareTestEnv(t)
	if !miso.GetPropBool(PropOpenUrl) {
		t.Fatalf("MISO_TICKETBOX_OPEN_URL=true ignored: %s = false, want true", PropOpenUrl)
	}
	if got := miso.GetPropStr(PropRemoteBaseUrl); got != baseUrl {
		t.Fatalf("MISO_TICKETBOX_REMOTE_BASE_URL ignored: %s = %q, want %q", PropRemoteBaseUrl, got, baseUrl)
	}
}

func TestRemoteBaseUrlDefaultsEmpty(t *testing.T) {
	if PropRemoteBaseUrl != "ticketbox.remote.base-url" {
		t.Fatalf("PropRemoteBaseUrl = %q, want %q", PropRemoteBaseUrl, "ticketbox.remote.base-url")
	}
	if got := miso.GetPropStr(PropRemoteBaseUrl); got != "" {
		t.Fatalf("%s default = %q, want empty", PropRemoteBaseUrl, got)
	}
}
