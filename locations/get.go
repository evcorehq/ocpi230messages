package locations

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

// get is the part that every GET request shares.
type get struct{}

// Method returns "GET".
func (get) Method() string { return http.MethodGet }

// Body returns nil: a GET request has no body.
func (get) Body() json.RawMessage { return nil }

func (get) sealed() {}

// GetList is the request for a page of the Locations of a CPO, on the Sender
// Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, GET List: Request Parameters.
type GetList struct {
	get

	page ocpi230http.PageRequest
}

// NewGetList creates a [GetList]. Every parameter of page is optional.
func NewGetList(page ocpi230http.PageRequest) GetList {
	return GetList{get: get{}, page: page}
}

// Page returns the parameters date_from, date_to, offset and limit.
func (g GetList) Page() ocpi230http.PageRequest { return g.page }

// URL returns the URL of the request. See [Request].
func (g GetList) URL(endpoint types.URL) (string, error) {
	query := url.Values{}
	g.page.Write(query)

	return request.URL(endpoint, nil, query)
}

// GetObjectFields holds the fields of a [GetObject].
type GetObjectFields struct {
	// LocationId is location_id, required: "Location.id of the Location object
	// to retrieve."
	LocationId types.CiString36
	// EvseUid is evse_uid: "Evse.uid, required when requesting an EVSE or
	// Connector object."
	EvseUid *types.CiString36
	// ConnectorId is connector_id: "Connector.id, required when requesting a
	// Connector object."
	ConnectorId *types.CiString36
}

// GetObject is the request for one Location, EVSE or Connector of a CPO, on the
// Sender Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, GET Object: Request Parameters.
type GetObject struct {
	get

	path objectPath
}

// NewGetObject creates a [GetObject]. It returns an error that joins one
// [*types.ValidationError] for each missing parameter, which wraps
// [types.ErrEmptyValue]. EvseUid is missing if only ConnectorId is set.
func NewGetObject(fields GetObjectFields) (GetObject, error) {
	path, err := newObjectPath(
		getObjectSection, fields.LocationId, fields.EvseUid, fields.ConnectorId,
	)
	if err != nil {
		return GetObject{}, err
	}

	return GetObject{get: get{}, path: path}, nil
}

// LocationId returns the parameter location_id.
func (g GetObject) LocationId() types.CiString36 { return g.path.locationId }

// EvseUid returns the parameter evse_uid, or nil.
func (g GetObject) EvseUid() *types.CiString36 {
	return copyPointer(g.path.evseUid)
}

// ConnectorId returns the parameter connector_id, or nil.
func (g GetObject) ConnectorId() *types.CiString36 {
	return copyPointer(g.path.connectorId)
}

// URL returns the URL of the request. See [Request].
func (g GetObject) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, g.path.parameters(), nil)
}
