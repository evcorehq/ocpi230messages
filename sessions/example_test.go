//go:build !functional && !integration

package sessions_test

import (
	"fmt"
	"net/http"
	"net/url"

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

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL, and is empty here.
func ExampleParseSender() {
	query := url.Values{"date_from": {"2019-01-28T12:00:00Z"}}

	request, err := sessions.ParseSender(http.MethodGet, "", query, nil)
	if err != nil {
		fmt.Println(err)

		return
	}

	if list, isList := request.(sessions.GetList); isList {
		fmt.Println("Sessions since", list.Page().DateFrom())
	}
	// Output:
	// Sessions since 2019-01-28T12:00:00Z
}
