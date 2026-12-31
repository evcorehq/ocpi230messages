//go:build !functional && !integration

package invoicereconciliation_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/invoicereconciliation"
	types "github.com/evcorehq/ocpi230types"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// An eMSP asks a CPO for all its records, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL(
		"https://www.server.com/ocpi/2.3.0/invoicereconciliation",
	)
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := invoicereconciliation.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/invoicereconciliation?limit=100 <nil>
}

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := invoicereconciliation.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}},
	)
	fmt.Println(request.Page().Offset(), err)
	// Output:
	// 50 <nil>
}

// A CPO asks an eMSP for one of its records, to check it.
func ExampleNewGetRecord() {
	endpoint, _ := types.NewURL(
		"https://ocpi.server.com/2.3.0/invoicereconciliation",
	)
	countryCode, _ := types.NewCiString2("NL")
	partyId, _ := types.NewCiString3("TNM")
	id, _ := types.NewCiString36("12")

	request, err := invoicereconciliation.NewGetRecord(
		invoicereconciliation.GetRecordFields{
			CountryCode: countryCode, PartyId: partyId, Id: id,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://ocpi.server.com/2.3.0/invoicereconciliation/NL/TNM/12 <nil>
}

// An eMSP reads a request. The path is the part of the URL after its own
// endpoint URL.
func ExampleParseReceiver() {
	request, err := invoicereconciliation.ParseReceiver(
		http.MethodGet, "/NL/TNM/12", nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	get, isGet := request.(invoicereconciliation.GetRecord)
	if isGet {
		fmt.Println(get.CountryCode(), get.PartyId(), get.Id())
	}
	// Output:
	// NL TNM 12
}
