package locations

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

// patch is a PATCH request for an object T, the part that every PATCH request
// shares.
type patch[T ocpi230messages.Patchable] struct {
	target

	changes ocpi230messages.Patch[T]
}

// bodyFields is the body of a PATCH request, as [ocpi230messages.Patch] gives
// it: Field returns nil if a field is missing or null.
type bodyFields interface {
	Field(name string) json.RawMessage
}

// rawFields holds the fields of a body that [ocpi230messages.NewPatch] refuses.
type rawFields map[string]json.RawMessage

// Field returns the JSON value of a field, or nil if it is missing or null.
func (f rawFields) Field(name string) json.RawMessage {
	if string(f[name]) == request.Null {
		return nil
	}

	return f[name]
}

// matcher returns an error for each identifier in the body that is not the same
// as in the URL. An identifier that is missing or null is not checked.
type matcher func(named target, body bodyFields) error

// newPatch creates a patch for the object that named names.
func newPatch[T ocpi230messages.Patchable](
	named target, changes ocpi230messages.Patch[T], match matcher,
) (patch[T], error) {
	err := errors.Join(
		request.Require(patchSection, append(
			named.parameters(), request.Parameter{
				Name: "last_updated", Type: "DateTime",
				Value: string(changes.Field("last_updated")),
			},
		)...),
		match(named, changes),
	)
	if err != nil {
		return patch[T]{}, err
	}

	return patch[T]{target: named, changes: changes}, nil
}

// Method returns "PATCH".
func (patch[T]) Method() string { return http.MethodPatch }

// Body returns the JSON of the fields that change. For a request that was
// received, it is the JSON as received.
func (p patch[T]) Body() json.RawMessage { return p.changes.Body() }

// Patch returns the fields that change. Its Apply method puts them on the
// stored object.
func (p patch[T]) Patch() ocpi230messages.Patch[T] { return p.changes }

// PatchLocationFields holds the fields of a [PatchLocation]. Each one is
// required.
type PatchLocationFields struct {
	// CountryCode is country_code: the country code of the CPO.
	CountryCode types.CiString2
	// PartyId is party_id: the party ID of the CPO.
	PartyId types.CiString3
	// LocationId is location_id: the id of the Location to change.
	LocationId types.CiString36
	// Patch holds the fields of the Location that change.
	Patch ocpi230messages.Patch[types.Location]
}

// PatchLocation is the request of a CPO to change fields of a Location, on the
// Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface, PATCH Method.
type PatchLocation struct{ patch[types.Location] }

// NewPatchLocation creates a [PatchLocation].
//
// It returns an error that joins one [*types.ValidationError] for each fault. A
// parameter that is empty, or a Patch that was never set, wraps
// [types.ErrEmptyValue]. A country_code, a party_id or an id in the Patch that
// is not the same as the parameter wraps [types.ErrInvalidValue].
func NewPatchLocation(fields PatchLocationFields) (PatchLocation, error) {
	created, err := newPatch(target{
		owner: owner{countryCode: fields.CountryCode, partyId: fields.PartyId},
		path: objectPath{
			locationId: fields.LocationId, evseUid: nil, connectorId: nil,
		},
	}, fields.Patch, matchLocationPatch)

	return PatchLocation{patch: created}, err
}

// PatchEVSEFields holds the fields of a [PatchEVSE]. Each one is required.
type PatchEVSEFields struct {
	// CountryCode is country_code: the country code of the CPO.
	CountryCode types.CiString2
	// PartyId is party_id: the party ID of the CPO.
	PartyId types.CiString3
	// LocationId is location_id: the id of the Location of the EVSE.
	LocationId types.CiString36
	// EvseUid is evse_uid: the uid of the EVSE to change.
	EvseUid types.CiString36
	// Patch holds the fields of the EVSE that change.
	Patch ocpi230messages.Patch[types.EVSE]
}

// PatchEVSE is the request of a CPO to change fields of an EVSE, on the
// Receiver Interface. It is "the most common type of update message", because
// it reports a new status. The status REMOVED deletes the EVSE.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface, PATCH Method.
type PatchEVSE struct{ patch[types.EVSE] }

// NewPatchEVSE creates a [PatchEVSE]. It returns the errors of
// [NewPatchLocation], but of the identifiers in the Patch it checks the uid.
func NewPatchEVSE(fields PatchEVSEFields) (PatchEVSE, error) {
	created, err := newPatch(target{
		owner: owner{countryCode: fields.CountryCode, partyId: fields.PartyId},
		path: objectPath{
			locationId: fields.LocationId, evseUid: &fields.EvseUid,
			connectorId: nil,
		},
	}, fields.Patch, matchEVSEPatch)

	return PatchEVSE{patch: created}, err
}

// EvseUid returns the parameter evse_uid.
func (p PatchEVSE) EvseUid() types.CiString36 {
	return valueOf(p.path.evseUid)
}

// matchLocationPatch checks the country_code, the party_id and the id.
func matchLocationPatch(named target, body bodyFields) error {
	return errors.Join(
		matchField(request.Field{
			Name: countryCodeName, Type: ciString2Type,
			Value: body.Field(countryCodeName),
		}, named.owner.countryCode, types.NewCiString2),
		matchField(request.Field{
			Name: partyIdName, Type: ciString3Type,
			Value: body.Field(partyIdName),
		}, named.owner.partyId, types.NewCiString3),
		matchField(request.Field{
			Name: idName, Type: ciString36Type, Value: body.Field(idName),
		}, named.path.locationId, types.NewCiString36),
	)
}

// matchEVSEPatch checks the uid.
func matchEVSEPatch(named target, body bodyFields) error {
	return matchField(request.Field{
		Name: uidName, Type: ciString36Type, Value: body.Field(uidName),
	}, *named.path.evseUid, types.NewCiString36)
}

// matchField returns an error if the field has a value that is not the same as
// inURL. So a PATCH cannot rename an object.
func matchField[T request.Text[T]](
	field request.Field, inURL T, create func(value string) (T, error),
) error {
	if field.Value == nil {
		return nil
	}

	inBody, err := request.ReadText(patchSection, field, create)
	if err != nil {
		return err
	}

	return request.Match(field.Name, field.Type, patchSection, inURL, inBody)
}

// readPatch creates a patch from a request that was received.
func readPatch[T ocpi230messages.Patchable](
	segments []string, body json.RawMessage, match matcher,
) (patch[T], error) {
	party, ownerErr := readOwner(patchSection, segments)
	path, pathErr := readObjectPath(patchSection, segments[ownerSegments:])
	changes, bodyErr := ocpi230messages.NewPatch[T](body)

	named := target{owner: party, path: path}

	// Only one of them has fields: changes has none if NewPatch refused body.
	err := errors.Join(
		ownerErr, pathErr, bodyErr,
		match(named, changes), match(named, refusedFields(body, bodyErr)),
	)
	if err != nil {
		return patch[T]{}, err
	}

	return patch[T]{target: named, changes: changes}, nil
}

// refusedFields returns the fields of a body that NewPatch refused only for its
// last_updated, so that the other faults come back too. It returns none for any
// other body.
func refusedFields(body json.RawMessage, bodyErr error) rawFields {
	if bodyErr == nil || errors.Is(bodyErr, ocpi230http.ErrInvalidJSON) {
		return nil
	}

	var fields rawFields

	if json.Unmarshal(body, &fields) != nil {
		return nil
	}

	return fields
}
