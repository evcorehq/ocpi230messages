//go:build !functional && !integration

package locations_test

import (
	"fmt"
	"net/http"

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

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := locations.ParseSender(http.MethodGet, "/LOC1/3256", nil)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case locations.GetList:
		fmt.Println("the list", request.Page())
	case locations.GetObject:
		fmt.Println("one object", request.LocationId(), request.EvseUid())
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// one object LOC1 3256
}
