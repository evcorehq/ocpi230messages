package locations

import (
	"errors"
	"slices"

	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	countryCodeName = "country_code"
	partyIdName     = "party_id"
	locationIdName  = "location_id"
	evseUidName     = "evse_uid"
	connectorIdName = "connector_id"
	idName          = "id"
	uidName         = "uid"

	ciString2Type  = "CiString(2)"
	ciString3Type  = "CiString(3)"
	ciString36Type = "CiString(36)"

	getObjectSection = "Locations, GET Object: Request Parameters"
	getOwnedSection  = "Locations, Receiver Interface, GET Method"
	putSection       = "Locations, Receiver Interface, PUT Method"
	patchSection     = "Locations, Receiver Interface, PATCH Method"

	countryCodeSegment = 0
	partyIdSegment     = 1
	// ownerSegments is the number of segments that name the owner.
	ownerSegments = 2
	// noSegments is the number of segments of the path of a list.
	noSegments = 0
	// locationSegments, evseSegments and connectorSegments are the numbers of
	// segments after the owner that name each object.
	locationSegments  = 1
	evseSegments      = 2
	connectorSegments = 3
)

// owner is the party that owns a Client Owned Object.
type owner struct {
	countryCode types.CiString2
	partyId     types.CiString3
}

// parameters returns the segments that name the owner.
func (o owner) parameters() []request.Parameter {
	return []request.Parameter{
		{
			Name: countryCodeName, Type: ciString2Type,
			Value: o.countryCode.Value(),
		},
		{Name: partyIdName, Type: ciString3Type, Value: o.partyId.Value()},
	}
}

// readOwner returns the owner in the first segments, which are at least
// ownerSegments.
func readOwner(section string, segments []string) (owner, error) {
	countryCode, countryErr := request.Read(section, request.Parameter{
		Name: countryCodeName, Type: ciString2Type,
		Value: segments[countryCodeSegment],
	}, types.NewCiString2)
	partyId, partyErr := request.Read(section, request.Parameter{
		Name: partyIdName, Type: ciString3Type,
		Value: segments[partyIdSegment],
	}, types.NewCiString3)

	return owner{countryCode: countryCode, partyId: partyId},
		errors.Join(countryErr, partyErr)
}

// target is the object that a PUT or a PATCH request changes.
type target struct {
	owner owner
	path  objectPath
}

// URL returns the URL of the request. See [Request].
func (t target) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, t.parameters(), nil)
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.owner.countryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.owner.partyId }

// LocationId returns the parameter location_id.
func (t target) LocationId() types.CiString36 { return t.path.locationId }

// parameters returns every segment of the URL.
func (t target) parameters() []request.Parameter {
	return slices.Concat(t.owner.parameters(), t.path.parameters())
}

func (target) sealed() {}

// objectPath names a Location, an EVSE or a Connector.
type objectPath struct {
	locationId  types.CiString36
	evseUid     *types.CiString36
	connectorId *types.CiString36
}

// newObjectPath creates an objectPath from the parameters of a request. A
// Connector needs an EVSE.
func newObjectPath(
	section string,
	locationId types.CiString36,
	evseUid, connectorId *types.CiString36,
) (objectPath, error) {
	path := objectPath{
		locationId: locationId, evseUid: evseUid, connectorId: connectorId,
	}
	parameters := path.parameters()

	if connectorId != nil && evseUid == nil {
		parameters = append(parameters, idParameter(evseUidName, ""))
	}

	err := request.Require(section, parameters...)
	if err != nil {
		return objectPath{}, err
	}

	// The copies share no memory with the caller.
	path.evseUid = copyPointer(evseUid)
	path.connectorId = copyPointer(connectorId)

	return path, nil
}

// readObjectPath returns the objectPath in segments, which are one to three.
func readObjectPath(section string, segments []string) (objectPath, error) {
	var found objectPath

	errs := make([]error, len(segments))

	names := []string{locationIdName, evseUidName, connectorIdName}

	for index, segment := range segments {
		value, err := request.Read(
			section, idParameter(names[index], segment), types.NewCiString36,
		)
		errs[index] = err

		switch names[index] {
		case locationIdName:
			found.locationId = value
		case evseUidName:
			found.evseUid = &value
		default:
			found.connectorId = &value
		}
	}

	return found, errors.Join(errs...)
}

// parameters returns the segments that name the object.
func (p objectPath) parameters() []request.Parameter {
	found := []request.Parameter{
		idParameter(locationIdName, p.locationId.Value()),
	}

	if p.evseUid != nil {
		found = append(found, idParameter(evseUidName, p.evseUid.Value()))
	}

	if p.connectorId != nil {
		found = append(
			found, idParameter(connectorIdName, p.connectorId.Value()),
		)
	}

	return found
}

// idParameter returns the parameter name, a CiString(36).
func idParameter(name, value string) request.Parameter {
	return request.Parameter{Name: name, Type: ciString36Type, Value: value}
}

// copyPointer returns a pointer to a copy of *value, or nil if value is nil.
func copyPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}
