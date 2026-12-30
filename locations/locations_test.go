//go:build !functional && !integration

package locations_test

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/locations"
	types "github.com/evcorehq/ocpi230types"
)

const (
	endpoint = "https://www.server.com/ocpi/2.3.0/locations"

	locationPath  = "/BE/BEC/LOC1"
	evsePath      = locationPath + "/3256"
	connectorPath = evsePath + "/1"

	connectorJSON = `{"id":"1","standard":"IEC_62196_T2","format":"SOCKET",` +
		`"power_type":"AC_3_PHASE","max_voltage":230,"max_amperage":32,` +
		`"last_updated":"2019-06-24T12:39:09Z"}`
	evseJSON = `{"uid":"3256","status":"AVAILABLE","connectors":[` +
		connectorJSON + `],"last_updated":"2019-06-24T12:39:09Z"}`
	locationJSON = `{"country_code":"BE","party_id":"BEC","id":"LOC1",` +
		`"publish":true,"address":"F.Rooseveltlaan 3A","city":"Gent",` +
		`"country":"BEL","coordinates":{"latitude":"51.047599",` +
		`"longitude":"3.729944"},"time_zone":"Europe/Brussels",` +
		`"last_updated":"2019-06-24T12:39:09Z"}`

	locationId = "LOC1"
	evseId     = "3256"

	limitName  = "limit"
	offsetName = "offset"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
	locationIdName  = "location_id"
	evseUidName     = "evse_uid"
	connectorIdName = "connector_id"
	idName          = "id"
)

// must returns value, or stops the test if there is an error.
func must[T any](tb testing.TB) func(value T, err error) T {
	tb.Helper()

	return func(value T, err error) T {
		tb.Helper()

		if err != nil {
			tb.Fatal(err)
		}

		return value
	}
}

// object returns the object in text.
//
//nolint:ireturn // T is a concrete class of ocpi230types.
func object[T ocpi230http.Object](t *testing.T, text string) T {
	t.Helper()

	return must[ocpi230http.Decoded[T]](t)(
		ocpi230http.Decode[T]([]byte(text)),
	).Value
}

// newId returns the CiString(36) in text.
func newId(t *testing.T, text string) types.CiString36 {
	t.Helper()

	return must[types.CiString36](t)(types.NewCiString36(text))
}

// checkFaults checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFaults(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel)
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

// checkRequest checks the method, the URL and the body of a request.
func checkRequest(
	t *testing.T, got locations.Request, method, path, body string,
) {
	t.Helper()

	text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil || text != endpoint+path {
		t.Errorf("got the URL %s, %v, want %s", text, err, endpoint+path)
	}

	if got.Method() != method || string(got.Body()) != body {
		t.Errorf("got %s, %s", got.Method(), got.Body())
	}
}

func TestGetList_KeepsThePage(t *testing.T) {
	t.Parallel()

	query := url.Values{limitName: {"100"}, offsetName: {"50"}}

	page := must[ocpi230http.PageRequest](t)(ocpi230http.ParsePageRequest(
		query,
	))
	sent := locations.NewGetList(page)
	checkRequest(t, sent, http.MethodGet, "?limit=100&offset=50", "")

	for _, path := range []string{"", "/"} {
		got, err := locations.ParseSender(
			http.MethodGet, path, query,
		)
		if err != nil || !reflect.DeepEqual(got, sent) {
			t.Errorf("%q: got %v, %v, want %v", path, got, err, sent)
		}
	}
}

func TestGetObject_NamesEachObject(t *testing.T) {
	t.Parallel()

	evseUid, connectorId := newId(t, evseId), newId(t, "1")

	for path, fields := range map[string]locations.GetObjectFields{
		"/LOC1": {
			LocationId: newId(t, locationId), EvseUid: nil, ConnectorId: nil,
		},
		"/LOC1/3256": {
			LocationId: newId(t, locationId), EvseUid: &evseUid,
			ConnectorId: nil,
		},
		"/LOC1/3256/1": {
			LocationId: newId(t, locationId), EvseUid: &evseUid,
			ConnectorId: &connectorId,
		},
	} {
		sent := must[locations.GetObject](t)(locations.NewGetObject(fields))
		checkRequest(t, sent, http.MethodGet, path, "")

		got := locations.GetObjectFields{
			LocationId: sent.LocationId(), EvseUid: sent.EvseUid(),
			ConnectorId: sent.ConnectorId(),
		}
		if !reflect.DeepEqual(got, fields) {
			t.Errorf("got %v, want %v", got, fields)
		}

		received, err := locations.ParseSender(http.MethodGet, path, nil)
		if err != nil || !reflect.DeepEqual(received, sent) {
			t.Errorf("%s: got %v, %v, want %v", path, received, err, sent)
		}
	}
}

func TestGetObject_ConnectorNeedsAnEVSE(t *testing.T) {
	t.Parallel()

	connectorId := newId(t, "1")

	_, err := locations.NewGetObject(locations.GetObjectFields{
		LocationId: types.CiString36{}, EvseUid: nil, ConnectorId: &connectorId,
	})

	checkFaults(t, err, types.ErrEmptyValue, locationIdName, evseUidName)
}

func TestGetClientOwnedObject_NamesTheOwner(t *testing.T) {
	t.Parallel()

	evseUid := newId(t, evseId)

	sent := must[locations.GetClientOwnedObject](t)(
		locations.NewGetClientOwnedObject(locations.GetClientOwnedObjectFields{
			GetObjectFields: locations.GetObjectFields{
				LocationId: newId(t, locationId), EvseUid: &evseUid,
				ConnectorId: nil,
			},
			CountryCode: must[types.CiString2](t)(types.NewCiString2("BE")),
			PartyId:     must[types.CiString3](t)(types.NewCiString3("BEC")),
		}),
	)
	checkRequest(t, sent, http.MethodGet, evsePath, "")

	if sent.CountryCode().Value() != "BE" || sent.PartyId().Value() != "BEC" {
		t.Errorf("got %s, %s", sent.CountryCode(), sent.PartyId())
	}

	got, err := locations.ParseReceiver(http.MethodGet, evsePath, nil)
	if err != nil || !reflect.DeepEqual(got, sent) {
		t.Errorf("got %v, %v, want %v", got, err, sent)
	}

	var none locations.GetClientOwnedObjectFields

	_, err = locations.NewGetClientOwnedObject(none)
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, locationIdName,
	)
}

func TestParseSender_Refuses(t *testing.T) {
	t.Parallel()

	_, err := locations.ParseSender(http.MethodGet, "/LOC1/3256/1/2", nil)
	checkIs(t, err, ocpi230messages.ErrUnknownRequest)

	_, err = locations.ParseSender(http.MethodPut, "/LOC1", nil)
	checkIs(t, err, ocpi230messages.ErrMethodNotAllowed)

	_, err = locations.ParseSender(http.MethodGet, "//3256/", nil)
	checkFaults(t, err, types.ErrEmptyValue, locationIdName, connectorIdName)

	_, err = locations.ParseSender(
		http.MethodGet, "", url.Values{limitName: {"-1"}},
	)
	checkFaults(t, err, types.ErrInvalidValue, limitName)
}

// checkIs checks that err wraps want.
func checkIs(t *testing.T, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}

func TestParseReceiver_RefusesAnUnknownPath(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"", "/BE", "/BE/BEC", connectorPath + "/2"} {
		_, err := locations.ParseReceiver(http.MethodGet, path, nil)
		checkIs(t, err, ocpi230messages.ErrUnknownRequest)
	}

	_, err := locations.ParseReceiver(http.MethodGet, "/BEL/BECX/LOC1", nil)
	checkFaults(t, err, types.ErrInvalidValue, countryCodeName, partyIdName)
}

func TestParseReceiver_RefusesAnotherMethod(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodPost, http.MethodDelete, "get"} {
		_, err := locations.ParseReceiver(method, locationPath, nil)
		checkIs(t, err, ocpi230messages.ErrMethodNotAllowed)
	}
}
