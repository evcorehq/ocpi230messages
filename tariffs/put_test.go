//go:build !functional && !integration

package tariffs_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/tariffs"
	types "github.com/evcorehq/ocpi230types"
)

const (
	tariffJSON = `{"country_code":"NL","party_id":"TNM","id":"12",` +
		`"currency":"EUR","elements":[{"price_components":[` +
		`{"type":"TIME","price":2.00,"vat":10.0,"step_size":300}]}],` +
		`"tax_included":"NO","last_updated":"2024-05-02T14:15:01Z"}`
	idName = "id"

	once = 1
)

// newTariff returns the Tariff in text.
func newTariff(tb testing.TB, text string) types.Tariff {
	tb.Helper()

	return must[ocpi230http.Decoded[types.Tariff]](tb)(
		ocpi230http.Decode[types.Tariff](json.RawMessage(text)),
	).Value
}

func TestPutTariff_RoundTrips(t *testing.T) {
	t.Parallel()

	sent := must[tariffs.PutTariff](t)(
		tariffs.NewPutTariff(newTariff(t, tariffJSON)),
	)
	checkRequest(t, sent, http.MethodPut, tariffPath, string(sent.Body()))
	checkReceived(t, sent, tariffPath)

	if !reflect.DeepEqual(
		newTariff(t, string(sent.Body())), newTariff(t, tariffJSON),
	) {
		t.Errorf("got %s", sent.Body())
	}
}

func TestPutTariff_KeepsTheReceivedBody(t *testing.T) {
	t.Parallel()

	const path = "/nl/tnm/12"

	body := strings.Replace(tariffJSON, `{`, `{ "vendor": 1, `, once)

	// The case of an identifier makes no difference.
	received := must[tariffs.Request](t)(
		tariffs.ParseReceiver(http.MethodPut, path, []byte(body)),
	)
	checkRequest(t, received, http.MethodPut, path, body)

	got, isPut := received.(tariffs.PutTariff)
	if !isPut || got.Unknown() == nil ||
		!reflect.DeepEqual(got.Tariff(), newTariff(t, tariffJSON)) {
		t.Errorf("got %v", received)
	}
}

func TestPutTariff_UnknownIsACopy(t *testing.T) {
	t.Parallel()

	body := strings.Replace(tariffJSON, `{`, `{ "vendor": 1, `, once)

	received := must[tariffs.Request](t)(
		tariffs.ParseReceiver(http.MethodPut, "/NL/TNM/12", []byte(body)),
	)

	got, isPut := received.(tariffs.PutTariff)
	if !isPut {
		t.Fatalf("got %T", received)
	}

	for _, field := range got.Unknown() {
		clear(field.Value)
	}

	for _, field := range got.Unknown() {
		if string(field.Value) != "1" {
			t.Errorf("got %q, want the value as received", field.Value)
		}
	}
}

func TestPutTariff_RefusesAnotherObject(t *testing.T) {
	t.Parallel()

	for path, names := range map[string][]string{
		"/BE/BEC/1":  {countryCodeName, partyIdName, idName},
		"/NL/TNM/1":  {idName},
		"/BE/TNM/12": {countryCodeName},
		// A parameter that is wrong is not compared too.
		"/NLD/TNM/12": {countryCodeName},
	} {
		got, err := tariffs.ParseReceiver(
			http.MethodPut, path, []byte(tariffJSON),
		)
		checkRefused(t, got, err, types.ErrInvalidValue)
		checkFaults(t, err, types.ErrInvalidValue, names...)
	}
}

func TestPutTariff_NeedsAValidTariff(t *testing.T) {
	t.Parallel()

	_, err := tariffs.NewPutTariff(types.Tariff{})
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		tariffIdName, "elements", "tax_included",
	)

	got, err := tariffs.ParseReceiver(http.MethodPut, tariffPath, nil)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)

	got, err = tariffs.ParseReceiver(http.MethodPut, "/NL//12", []byte(`{}`))
	checkRefused(t, got, err, types.ErrEmptyValue)
}
