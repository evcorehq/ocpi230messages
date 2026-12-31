//go:build !functional && !integration

package tokens_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/tokens"
	types "github.com/evcorehq/ocpi230types"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// A CPO asks an eMSP for all its Tokens, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tokens")
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := tokens.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/tokens?limit=100 <nil>
}

// An eMSP reads a request. The path is the part of the URL after its own
// endpoint URL.
func ExampleParseSender() {
	request, err := tokens.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}}, nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	if list, isList := request.(tokens.GetList); isList {
		fmt.Println("from", list.Page().Offset())
	}
	// Output:
	// from 50
}
