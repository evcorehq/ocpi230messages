//go:build !functional && !integration

package locations_test

import (
	"net/http"
	"testing"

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

func TestPatch_SendsEachObject(t *testing.T) {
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
