//go:build !functional && !integration

package locations_test

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/locations"
	types "github.com/evcorehq/ocpi230types"
)

const (
	lastUpdatedName = "last_updated"

	// dateEnd is the end of a patch: its last_updated.
	dateEnd           = `"last_updated":"2026-12-30T08:00:00Z"}`
	statusJSON        = `{"status":"CHARGING",` + dateEnd
	locationPatchJSON = `{"id":"loc1","name":"Gent",` + dateEnd
	connectorPatch    = `{"id":"1","max_amperage":16,` + dateEnd
)

// changesOf returns the patch in body.
func changesOf[T ocpi230messages.Patchable](
	t *testing.T, body string,
) ocpi230messages.Patch[T] {
	t.Helper()

	return must[ocpi230messages.Patch[T]](t)(
		ocpi230messages.NewPatch[T]([]byte(body)),
	)
}

// newOwner returns the country code and the party ID of the CPO.
func newOwner(t *testing.T) (types.CiString2, types.CiString3) {
	t.Helper()

	return must[types.CiString2](t)(types.NewCiString2("BE")),
		must[types.CiString3](t)(types.NewCiString3("BEC"))
}

func TestPatch_SendsAndReadsEachObject(t *testing.T) {
	t.Parallel()

	countryCode, partyId := newOwner(t)

	location := must[locations.PatchLocation](t)(locations.NewPatchLocation(
		locations.PatchLocationFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId),
			Patch:      changesOf[types.Location](t, locationPatchJSON),
		},
	))
	evse := must[locations.PatchEVSE](t)(locations.NewPatchEVSE(
		locations.PatchEVSEFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			Patch: changesOf[types.EVSE](t, statusJSON),
		},
	))
	connector := must[locations.PatchConnector](t)(locations.NewPatchConnector(
		locations.PatchConnectorFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			ConnectorId: newId(t, "1"),
			Patch:       changesOf[types.Connector](t, connectorPatch),
		},
	))

	for _, test := range []struct {
		sent       locations.Request
		path, body string
	}{
		{location, locationPath, locationPatchJSON},
		{evse, evsePath, statusJSON},
		{connector, connectorPath, connectorPatch},
	} {
		checkRequest(t, test.sent, http.MethodPatch, test.path, test.body)

		got, err := locations.ParseReceiver(
			http.MethodPatch, test.path, []byte(test.body),
		)
		if err != nil || !reflect.DeepEqual(got, test.sent) {
			t.Errorf("got %v, %v, want %v", got, err, test.sent)
		}
	}

	if evse.EvseUid() != connector.EvseUid() ||
		connector.ConnectorId() != newId(t, "1") {
		t.Errorf("got %s, %s", connector.EvseUid(), connector.ConnectorId())
	}
}

func TestPatch_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var noLocation locations.PatchLocationFields

	_, err := locations.NewPatchLocation(noLocation)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, lastUpdatedName,
	)

	var noEVSE locations.PatchEVSEFields

	_, err = locations.NewPatchEVSE(noEVSE)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, evseUidName, lastUpdatedName,
	)

	var noConnector locations.PatchConnectorFields

	_, err = locations.NewPatchConnector(noConnector)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, evseUidName, connectorIdName, lastUpdatedName,
	)
}

func TestPatch_MustMatchItsParameters(t *testing.T) {
	t.Parallel()

	countryCode, partyId := newOwner(t)
	fields := locations.PatchLocationFields{
		CountryCode: countryCode, PartyId: partyId,
		LocationId: newId(t, locationId),
		Patch: changesOf[types.Location](
			t, `{"country_code":"NL","party_id":1,"id":"LOC2",`+dateEnd,
		),
	}

	got, err := locations.NewPatchLocation(fields)
	checkFaults(
		t, err, types.ErrInvalidValue, countryCodeName, partyIdName, idName,
	)

	if got.Body() != nil {
		t.Errorf("got %v", got)
	}

	fields.Patch = changesOf[types.Location](t, `{"id":null,`+dateEnd)

	_, err = locations.NewPatchLocation(fields)
	if err != nil {
		t.Errorf("an id that is null: %v", err)
	}
}

func TestPatch_CannotRenameAnEVSEOrAConnector(t *testing.T) {
	t.Parallel()

	countryCode, partyId := newOwner(t)

	evse, err := locations.NewPatchEVSE(locations.PatchEVSEFields{
		CountryCode: countryCode, PartyId: partyId,
		LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
		Patch: changesOf[types.EVSE](t, `{"uid":"2",`+dateEnd),
	})
	checkFaults(t, err, types.ErrInvalidValue, "uid")

	connector, err := locations.NewPatchConnector(
		locations.PatchConnectorFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			ConnectorId: newId(t, "2"),
			Patch:       changesOf[types.Connector](t, connectorPatch),
		},
	)
	checkFaults(t, err, types.ErrInvalidValue, idName)

	if evse.Body() != nil || connector.Body() != nil {
		t.Errorf("got %v, %v", evse, connector)
	}
}

func TestParseReceiver_PatchMustMatchTheURL(t *testing.T) {
	t.Parallel()

	const other = `{"country_code":"NL","party_id":"TNM","id":"2","uid":"2",` +
		dateEnd

	for path, fields := range map[string][]string{
		locationPath:  {countryCodeName, partyIdName, idName},
		evsePath:      {"uid"},
		connectorPath: {idName},
	} {
		got, err := locations.ParseReceiver(
			http.MethodPatch, path, []byte(other),
		)
		checkRefused(t, got, err, types.ErrInvalidValue)
		checkFaults(t, err, types.ErrInvalidValue, fields...)
	}

	got, err := locations.ParseReceiver(
		http.MethodPatch, connectorPath, []byte(`{"id":1,`+dateEnd),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, idName)

	_, err = locations.ParseReceiver(
		http.MethodPatch, connectorPath, []byte(`{"id":null,`+dateEnd),
	)
	if err != nil {
		t.Errorf("an id that is null: %v", err)
	}
}

func TestParseReceiver_ComparesTheOtherIdentifiersOfAPatch(t *testing.T) {
	t.Parallel()

	got, err := locations.ParseReceiver(
		http.MethodPatch, "/BE//LOC2", []byte(locationPatchJSON),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)

	if !slices.EqualFunc(
		types.ValidationErrors(err), []string{partyIdName, idName},
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field
		},
	) {
		t.Errorf("got %v, want the faults of the URL and the body", err)
	}
}

func TestParseReceiver_ComparesAPatchWithAWrongDate(t *testing.T) {
	t.Parallel()

	for body, want := range map[string][]string{
		`{"id":"LOC2"}`:                     {lastUpdatedName, idName},
		`{"id":"LOC2","last_updated":1}`:    {lastUpdatedName, idName},
		`{"id":null,"last_updated":1}`:      {lastUpdatedName},
		`{"id":"LOC1","last_updated":null}`: {lastUpdatedName},
		`["id"]`:                            {""},
	} {
		got, err := locations.ParseReceiver(
			http.MethodPatch, locationPath, []byte(body),
		)
		if got != nil {
			t.Errorf("%s: got %v", body, got)
		}

		if !slices.EqualFunc(
			types.ValidationErrors(err), want,
			func(fault *types.ValidationError, field string) bool {
				return fault.Field == field
			},
		) {
			t.Errorf("%s: got %v, want faults of %q", body, err, want)
		}
	}
}

func TestParseReceiver_PatchNeedsLastUpdated(t *testing.T) {
	t.Parallel()

	for _, path := range []string{locationPath, evsePath, connectorPath} {
		got, err := locations.ParseReceiver(
			http.MethodPatch, path, []byte("{}"),
		)
		checkRefused(t, got, err, types.ErrEmptyValue)
		checkFaults(t, err, types.ErrEmptyValue, lastUpdatedName)
	}

	got, err := locations.ParseReceiver(http.MethodPatch, "/BE//LOC1", nil)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)
	checkFaults(t, err, types.ErrEmptyValue, partyIdName)
}
