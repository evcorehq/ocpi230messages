//go:build !functional && !integration

package sessions_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/sessions"
	types "github.com/evcorehq/ocpi230types"
)

const (
	lastUpdatedName = "last_updated"
	dateEnd         = `"last_updated":"2020-03-09T10:32:09Z"}`
	patchJSON       = `{"kwh":15,` + dateEnd
)

// newPatchFields returns the fields of a PATCH of the Session in sessionJSON.
func newPatchFields(tb testing.TB, body string) sessions.PatchSessionFields {
	tb.Helper()

	return sessions.PatchSessionFields{
		CountryCode: newSession(tb).CountryCode(),
		PartyId:     newSession(tb).PartyId(), SessionId: newSession(tb).Id(),
		Patch: must[ocpi230messages.Patch[types.Session]](tb)(
			ocpi230messages.NewPatch[types.Session]([]byte(body)),
		),
	}
}

func TestPatchSession_RoundTrips(t *testing.T) {
	t.Parallel()

	for _, body := range []string{
		patchJSON, `{"id":"101","country_code":"nl","party_id":null,` + dateEnd,
	} {
		sent := must[sessions.PatchSession](t)(
			sessions.NewPatchSession(newPatchFields(t, body)),
		)
		checkRequest(t, sent, http.MethodPatch, sessionPath, body)

		got, err := sessions.ParseReceiver(
			http.MethodPatch, sessionPath, []byte(body),
		)
		if err != nil || !reflect.DeepEqual(got, sent) {
			t.Errorf(wantFormat, got, err, sent)
		}
	}
}

func TestPatchSession_ChangesTheStoredSession(t *testing.T) {
	t.Parallel()

	patch := must[sessions.PatchSession](t)(
		sessions.NewPatchSession(newPatchFields(t, patchJSON)),
	)

	got, err := patch.Patch().Apply(newSession(t))
	if err != nil || got.Value.Kwh().String() != "15" ||
		got.Value.Status() != types.SessionStatusPending {
		t.Errorf(wantFormat, got.Value, err, patchJSON)
	}
}

func TestPatchSession_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var fields sessions.PatchSessionFields

	_, err := sessions.NewPatchSession(fields)
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, sessionIdName, lastUpdatedName,
	)
}

func TestPatchSession_CannotRenameASession(t *testing.T) {
	t.Parallel()

	const renamed = `{"country_code":"BE","party_id":"BEC","id":"1",` + dateEnd

	_, err := sessions.NewPatchSession(newPatchFields(t, renamed))
	checkFaults(
		t, err, types.ErrInvalidValue, countryCodeName, partyIdName, idName,
	)

	_, err = sessions.ParseReceiver(
		http.MethodPatch, sessionPath, []byte(renamed),
	)
	checkFaults(
		t, err, types.ErrInvalidValue, countryCodeName, partyIdName, idName,
	)
}

func TestPatchSession_ReportsEveryFault(t *testing.T) {
	t.Parallel()

	_, err := sessions.ParseReceiver(
		http.MethodPatch, "/NLD/STK/101", []byte(`{"id":"1","last_updated":1}`),
	)
	checkFaults(
		t, err, types.ErrInvalidValue, countryCodeName, lastUpdatedName, idName,
	)

	got, err := sessions.ParseReceiver(http.MethodPatch, sessionPath, nil)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)
}
