//go:build !functional && !integration

package tariffs_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/tariffs"
	types "github.com/evcorehq/ocpi230types"
)

const (
	tariffPath = "/NL/TNM/12"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
	tariffIdName    = "tariff_id"
)

// getFields returns the fields that tariffPath names.
func getFields(tb testing.TB) tariffs.GetTariffFields {
	tb.Helper()

	return tariffs.GetTariffFields{
		CountryCode: must[types.CiString2](tb)(types.NewCiString2("NL")),
		PartyId:     must[types.CiString3](tb)(types.NewCiString3("TNM")),
		TariffId:    must[types.CiString36](tb)(types.NewCiString36("12")),
	}
}

// ownedRequest is a request to the Receiver Interface.
type ownedRequest interface {
	tariffs.Request
	CountryCode() types.CiString2
	PartyId() types.CiString3
	TariffId() types.CiString36
}

func TestOwnedRequests_RoundTrip(t *testing.T) {
	t.Parallel()

	fields := getFields(t)

	for method, sent := range map[string]ownedRequest{
		http.MethodGet: must[tariffs.GetTariff](t)(
			tariffs.NewGetTariff(fields),
		),
		http.MethodDelete: must[tariffs.DeleteTariff](t)(
			tariffs.NewDeleteTariff(tariffs.DeleteTariffFields(fields)),
		),
	} {
		checkRequest(t, sent, method, tariffPath, "")
		checkReceived(t, sent, tariffPath)

		if sent.CountryCode() != fields.CountryCode ||
			sent.PartyId() != fields.PartyId ||
			sent.TariffId() != fields.TariffId {
			t.Errorf("got %v", sent)
		}
	}
}

// checkReceived checks that ParseReceiver reads want from path.
func checkReceived(t *testing.T, want tariffs.Request, path string) {
	t.Helper()

	got, err := tariffs.ParseReceiver(want.Method(), path, want.Body())
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestReceiver_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var fields tariffs.GetTariffFields

	_, getErr := tariffs.NewGetTariff(fields)
	_, deleteErr := tariffs.NewDeleteTariff(tariffs.DeleteTariffFields(fields))
	_, readErr := tariffs.ParseReceiver(http.MethodGet, "///", nil)

	for _, err := range []error{getErr, deleteErr, readErr} {
		checkFaults(
			t, err, types.ErrEmptyValue,
			countryCodeName, partyIdName, tariffIdName,
		)
	}
}

func TestParseReceiver_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path string
		want         error
	}{
		{http.MethodGet, "", ocpi230messages.ErrUnknownRequest},
		{http.MethodDelete, "/NL/TNM", ocpi230messages.ErrUnknownRequest},
		{
			http.MethodDelete, tariffPath + slash,
			ocpi230messages.ErrUnknownRequest,
		},
		{http.MethodPost, tariffPath, ocpi230messages.ErrMethodNotAllowed},
		{http.MethodPatch, tariffPath, ocpi230messages.ErrMethodNotAllowed},
		{http.MethodDelete, "/NLD/TNM/12", types.ErrInvalidValue},
	} {
		got, err := tariffs.ParseReceiver(test.method, test.path, nil)
		if got != nil {
			t.Errorf("%v: got %v", test, got)
		}

		checkKind(t, err, test.want)
	}
}

func FuzzParseReceiver(f *testing.F) {
	f.Add(http.MethodGet, tariffPath, "")
	f.Add(http.MethodGet, "/NL/TNM/..", "")
	f.Add(http.MethodPut, tariffPath, tariffJSON)
	f.Add(http.MethodDelete, "/nl/tnm/%2F%3F", "")

	f.Fuzz(checkReceiver)
}

// checkReceiver checks that ParseReceiver returns one of the errors that it
// lists, or a request that is the same after it is built and read.
func checkReceiver(t *testing.T, method, path, body string) {
	t.Helper()

	got, err := tariffs.ParseReceiver(method, path, json.RawMessage(body))
	if err != nil {
		checkListed(t, err)

		return
	}

	text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil {
		checkDots(t, err)

		return
	}

	checkReceived(t, got, strings.TrimPrefix(text, endpoint))
}

// checkDots checks that err is only about identifiers "." or "..", which can be
// read, but not sent.
func checkDots(t *testing.T, err error) {
	t.Helper()

	checkKind(t, err, types.ErrInvalidValue)

	if slices.ContainsFunc(
		types.ValidationErrors(err), func(fault *types.ValidationError) bool {
			return fault.Value != "." && fault.Value != ".."
		},
	) {
		t.Errorf("got %v, want only faults of dot segments", err)
	}
}
