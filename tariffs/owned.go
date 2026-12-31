package tariffs

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/evcorehq/ocpi230messages/internal/receiver"
	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	getSection = "Tariffs, Receiver Interface, GET Method"

	tariffIdName   = "tariff_id"
	ciString36Type = "CiString(36)"
)

// target is the Tariff that a request to the Receiver Interface names.
type target struct {
	owner    receiver.Owner
	tariffId types.CiString36
}

// readTarget returns the target in segments, which are targetSegments.
func readTarget(section string, segments []string) (target, error) {
	owner, ownerErr := receiver.ReadOwner(section, segments)
	tariffId, tariffErr := request.Read(
		section, tariffParameter(segments[receiver.OwnerSegments]),
		types.NewCiString36,
	)

	return target{owner: owner, tariffId: tariffId},
		errors.Join(ownerErr, tariffErr)
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.owner.CountryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.owner.PartyId }

// TariffId returns the parameter tariff_id.
func (t target) TariffId() types.CiString36 { return t.tariffId }

// URL returns the URL of the request. See [Request].
func (t target) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, t.parameters(), nil)
}

// parameters returns every segment of the URL.
func (t target) parameters() []request.Parameter {
	return append(t.owner.Parameters(), tariffParameter(t.tariffId.Value()))
}

func (target) sealed() {}

// tariffParameter returns the parameter tariff_id.
func tariffParameter(value string) request.Parameter {
	return request.Parameter{
		Name: tariffIdName, Type: ciString36Type, Value: value,
	}
}

// GetTariffFields holds the fields of a [GetTariff].
type GetTariffFields struct {
	// CountryCode is country_code, required: "Country code of the CPO
	// performing the GET request on the eMSP's system."
	CountryCode types.CiString2
	// PartyId is party_id, required: "Party ID (Provider ID) of the CPO
	// performing the GET request on the eMSP's system."
	PartyId types.CiString3
	// TariffId is tariff_id, required: "Tariff.id of the Tariff object to
	// retrieve."
	TariffId types.CiString36
}

// GetTariff is the request of a CPO for one of its Tariffs in the eMSP's
// system, on the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, Receiver Interface, GET Method.
type GetTariff struct {
	target
}

// NewGetTariff creates a [GetTariff]. It returns an error that joins one
// [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewGetTariff(fields GetTariffFields) (GetTariff, error) {
	named := target{
		owner: receiver.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		tariffId: fields.TariffId,
	}

	err := request.Require(getSection, named.parameters()...)
	if err != nil {
		return GetTariff{}, err
	}

	return GetTariff{target: named}, nil
}

// Method returns "GET".
func (GetTariff) Method() string { return http.MethodGet }

// Body returns nil: a GET request has no body.
func (GetTariff) Body() json.RawMessage { return nil }
