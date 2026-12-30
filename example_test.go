//go:build !functional && !integration

package ocpi230messages_test

import (
	"fmt"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	types "github.com/evcorehq/ocpi230types"
)

// An eMSP lowers the maximum current of a Connector that it has stored.
func ExamplePatch_Apply() {
	stored, err := ocpi230http.Decode[types.Connector]([]byte(`{
		"id": "1", "standard": "IEC_62196_T2", "format": "SOCKET",
		"power_type": "AC_3_PHASE", "max_voltage": 230, "max_amperage": 32,
		"last_updated": "2019-06-24T12:39:09Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	patch, err := ocpi230messages.NewPatch[types.Connector]([]byte(`{
		"max_amperage": 16, "last_updated": "2026-12-30T08:00:00Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	changed, err := patch.Apply(stored.Value)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(changed.Value.MaxAmperage(), changed.Value.MaxVoltage())
	fmt.Println(changed.Value.LastUpdated())
	// Output:
	// 16 230
	// 2026-12-30T08:00:00Z
}
