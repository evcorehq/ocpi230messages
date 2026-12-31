//go:build !functional && !integration

package cdrs_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/cdrs"
	types "github.com/evcorehq/ocpi230types"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// An eMSP asks a CPO for all its CDRs, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs")
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := cdrs.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/cdrs?limit=100 <nil>
}

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := cdrs.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}},
	)
	fmt.Println(request.Page().Offset(), err)
	// Output:
	// 50 <nil>
}
