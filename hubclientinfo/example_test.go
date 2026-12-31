//go:build !functional && !integration

package hubclientinfo_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/hubclientinfo"
	types "github.com/evcorehq/ocpi230types"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// An eMSP asks a Hub for all its ClientInfo objects, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL(
		"https://www.server.com/ocpi/2.3.0/hubclientinfo",
	)
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := hubclientinfo.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/hubclientinfo?limit=100 <nil>
}

// A Hub reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := hubclientinfo.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}},
	)
	fmt.Println(request.Page().Offset(), err)
	// Output:
	// 50 <nil>
}
