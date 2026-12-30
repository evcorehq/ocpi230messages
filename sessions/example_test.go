//go:build !functional && !integration

package sessions_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/sessions"
	types "github.com/evcorehq/ocpi230types"
)

// noOffset asks for the first page.
const noOffset = 0

// An eMSP asks a CPO for the Sessions that changed since a date.
func ExampleNewGetList() {
	dateFrom, _ := types.NewDateTime("2019-01-28T12:00:00Z")
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/sessions")

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: &dateFrom, DateTo: nil, Offset: noOffset, Limit: nil,
	})

	request, err := sessions.NewGetList(page)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/sessions?date_from=2019-01-28T12%3A00%3A00Z <nil>
}

// An eMSP sends the preferences of the driver for a Session.
func ExampleNewPutChargingPreferences() {
	sessionId, _ := types.NewCiString36("1234")
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/sessions")

	preferences, _ := types.NewChargingPreferences(
		types.ChargingPreferencesFields{
			ProfileType: types.ProfileTypeGreen, DepartureTime: nil,
			EnergyNeed: nil, DischargeAllowed: nil,
		},
	)

	request, err := sessions.NewPutChargingPreferences(
		sessions.PutChargingPreferencesFields{
			SessionId: sessionId, ChargingPreferences: preferences,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	fmt.Println(string(request.Body()))
	// Output:
	// PUT https://www.server.com/ocpi/2.3.0/sessions/1234/charging_preferences <nil>
	// {"profile_type":"GREEN"}
}

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := sessions.ParseSender(
		http.MethodPut, "/1234/charging_preferences", nil,
		[]byte(`{"profile_type":"FAST"}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case sessions.GetList:
		fmt.Println("the list", request.Page())
	case sessions.PutChargingPreferences:
		fmt.Println(
			request.SessionId(), request.Preferences().ProfileType(),
		)
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// 1234 FAST
}
