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
	"github.com/evcorehq/ocpi230messages/locations"
	types "github.com/evcorehq/ocpi230types"
)

const (
	endpoint = "https://www.server.com/ocpi/2.3.0/locations"

	locationId = "LOC1"
	evseId     = "3256"

	limitName  = "limit"
	offsetName = "offset"

	locationIdName  = "location_id"
	evseUidName     = "evse_uid"
	connectorIdName = "connector_id"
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

	if !reflect.DeepEqual(sent.Page(), page) {
		t.Errorf("got the page %v, want %v", sent.Page(), page)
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
