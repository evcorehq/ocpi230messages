//go:build !functional && !integration

package locations_test

import (
	"fmt"

	"github.com/evcorehq/ocpi230messages/locations"
	types "github.com/evcorehq/ocpi230types"
)

// An eMSP asks a CPO for one Location.
func ExampleNewGetObject() {
	locationId, _ := types.NewCiString36("LOC1")
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/locations")

	request, err := locations.NewGetObject(locations.GetObjectFields{
		LocationId: locationId, EvseUid: nil, ConnectorId: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/locations/LOC1 <nil>
}
