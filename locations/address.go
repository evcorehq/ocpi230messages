package locations

import (
	"errors"

	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	locationIdName  = "location_id"
	evseUidName     = "evse_uid"
	connectorIdName = "connector_id"

	ciString36Type = "CiString(36)"

	getObjectSection = "Locations, GET Object: Request Parameters"

	// noSegments and connectorSegments are the numbers of segments in the path
	// of a list and in the longest path, that of a Connector.
	noSegments        = 0
	connectorSegments = 3
)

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
