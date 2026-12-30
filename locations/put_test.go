//go:build !functional && !integration

package locations_test

import (
	"net/http"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/locations"
	types "github.com/evcorehq/ocpi230types"
)

const (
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
)

// object returns the object in text.
//
//nolint:ireturn // T is a concrete class of ocpi230types.
func object[T ocpi230http.Object](t *testing.T, text string) T {
	t.Helper()

	return must[ocpi230http.Decoded[T]](t)(
		ocpi230http.Decode[T]([]byte(text)),
	).Value
}

func TestPut_SendsEachObject(t *testing.T) {
	t.Parallel()

	countryCode := must[types.CiString2](t)(types.NewCiString2("BE"))
	partyId := must[types.CiString3](t)(types.NewCiString3("BEC"))

	location := must[locations.PutLocation](t)(locations.NewPutLocation(
		object[types.Location](t, locationJSON),
	))
	checkRequest(t, location, http.MethodPut, locationPath, locationJSON)

	evse := must[locations.PutEVSE](t)(locations.NewPutEVSE(
		locations.PutEVSEFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId),
			EVSE:       object[types.EVSE](t, evseJSON),
		},
	))
	checkRequest(t, evse, http.MethodPut, evsePath, evseJSON)

	connector := must[locations.PutConnector](t)(locations.NewPutConnector(
		locations.PutConnectorFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			Connector: object[types.Connector](t, connectorJSON),
		},
	))
	checkRequest(t, connector, http.MethodPut, connectorPath, connectorJSON)
}

func TestPut_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	_, err := locations.NewPutLocation(types.Location{})
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, locationIdName,
	)

	var noEVSE locations.PutEVSEFields

	_, err = locations.NewPutEVSE(noEVSE)
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, locationIdName, evseUidName,
	)

	var noConnector locations.PutConnectorFields

	_, err = locations.NewPutConnector(noConnector)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, evseUidName, connectorIdName,
	)
}

func TestPut_ZeroValueHasNoIdentifiers(t *testing.T) {
	t.Parallel()

	var (
		evse      locations.PutEVSE
		connector locations.PutConnector
	)

	for _, id := range []types.CiString36{
		evse.EvseUid(), connector.EvseUid(), connector.ConnectorId(),
	} {
		if id != (types.CiString36{}) {
			t.Errorf("got %s", id)
		}
	}
}
