// Seam: config props and defaults — dtc.open-url default value and explicit override through miso props.
package config

import (
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func TestOpenUrlDefaultsFalse(t *testing.T) {
	if miso.GetPropBool(PropOpenUrl) {
		t.Fatalf("dtc.open-url default = true, want false")
	}
}

func TestOpenUrlExplicitTrue(t *testing.T) {
	prev := miso.GetPropBool(PropOpenUrl)
	miso.SetProp(PropOpenUrl, true)
	t.Cleanup(func() { miso.SetProp(PropOpenUrl, prev) })
	if !miso.GetPropBool(PropOpenUrl) {
		t.Fatalf("dtc.open-url explicit true = false, want true")
	}
}
