//go:build !functional && !integration

package locations_test

import (
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/locations"
	types "github.com/evcorehq/ocpi230types"
)

const (
	locationPath  = "/BE/BEC/LOC1"
	evsePath      = locationPath + "/3256"
	connectorPath = evsePath + "/1"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
)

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

func TestParseReceiver_RefusesAnUnknownPath(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"", "/BE", "/BE/BEC", connectorPath + "/2"} {
		got, err := locations.ParseReceiver(http.MethodGet, path, nil)
		checkRefused(t, got, err, ocpi230messages.ErrUnknownRequest)
	}

	got, err := locations.ParseReceiver(http.MethodGet, "/BEL/BECX/LOC1", nil)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, countryCodeName, partyIdName)
}

func TestParseReceiver_RefusesAnotherMethod(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodPost, http.MethodDelete, "get"} {
		got, err := locations.ParseReceiver(method, locationPath, nil)
		checkRefused(t, got, err, ocpi230messages.ErrMethodNotAllowed)
	}
}

// FuzzParseReceiver checks that a request that ParseReceiver accepts is the
// same after it is sent again.
func FuzzParseReceiver(f *testing.F) {
	for _, seed := range []string{
		connectorPath, "/BE/BEC/A%2FB", "/BE/BEC/..", "/BE//LOC1", "/BE",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, path string) {
		want, err := locations.ParseReceiver(http.MethodGet, path, nil)
		if err != nil {
			checkRefused(
				t, want, err, ocpi230messages.ErrUnknownRequest,
				types.ErrEmptyValue, types.ErrInvalidValue,
			)

			return
		}

		checkSentAgain(t, want, func(
			path string, _ url.Values,
		) (locations.Request, error) {
			return locations.ParseReceiver(http.MethodGet, path, nil)
		})
	})
}
