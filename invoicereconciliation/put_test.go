//go:build !functional && !integration

package invoicereconciliation_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/invoicereconciliation"
	types "github.com/evcorehq/ocpi230types"
)

func TestPutRecord_RoundTrips(t *testing.T) {
	t.Parallel()

	sent := must[invoicereconciliation.PutRecord](t)(
		invoicereconciliation.NewPutRecord(newRecord(t, recordJSON)),
	)
	checkRequest(t, sent, http.MethodPut, recordPath, string(sent.Body()))
	checkReceived(t, sent, recordPath)

	if !reflect.DeepEqual(
		newRecord(t, string(sent.Body())), newRecord(t, recordJSON),
	) {
		t.Errorf("got %s", sent.Body())
	}
}

func TestPutRecord_KeepsTheReceivedBody(t *testing.T) {
	t.Parallel()

	const path = "/nl/tnm/12"

	body := strings.Replace(recordJSON, `{`, `{ "vendor": 1, `, once)

	// The case of an identifier makes no difference.
	received := must[invoicereconciliation.Request](t)(
		invoicereconciliation.ParseReceiver(
			http.MethodPut, path, []byte(body),
		),
	)
	checkRequest(t, received, http.MethodPut, path, body)

	got, isPut := received.(invoicereconciliation.PutRecord)
	if !isPut ||
		!reflect.DeepEqual(got.Record(), newRecord(t, recordJSON)) {
		t.Errorf("got %v", received)
	}

	checkUnknownCopied(t, got.Unknown)
}

func TestPutRecord_RefusesAnotherObject(t *testing.T) {
	t.Parallel()

	for path, names := range map[string][]string{
		"/BE/BEC/1":  {countryCodeName, partyIdName, idName},
		"/NL/TNM/1":  {idName},
		"/BE/TNM/12": {countryCodeName},
		// A parameter that is wrong is not compared too.
		"/NLD/TNM/12": {countryCodeName},
	} {
		got, err := invoicereconciliation.ParseReceiver(
			http.MethodPut, path, []byte(recordJSON),
		)
		checkRefused(t, got, err, types.ErrInvalidValue)
		checkFaults(t, err, types.ErrInvalidValue, names...)
	}
}

func TestPutRecord_NeedsAValidRecord(t *testing.T) {
	t.Parallel()

	_, err := invoicereconciliation.NewPutRecord(
		types.InvoiceReconciliationRecord{},
	)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		idName, "cdrs",
	)

	got, err := invoicereconciliation.ParseReceiver(
		http.MethodPut, recordPath, nil,
	)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)

	got, err = invoicereconciliation.ParseReceiver(
		http.MethodPut, "/NL//12", []byte(`{}`),
	)
	checkRefused(t, got, err, types.ErrEmptyValue)
}
