package receiver

import (
	"errors"

	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

// OwnerSegments is the number of segments that name the owner in a URL.
const OwnerSegments = 2

const (
	countryCodeName = "country_code"
	partyIdName     = "party_id"

	ciString2Type = "CiString(2)"
	ciString3Type = "CiString(3)"

	countryCodeSegment = 0
	partyIdSegment     = 1
)

// Owner is the party that owns a Client Owned Object.
type Owner struct {
	// CountryCode is country_code.
	CountryCode types.CiString2
	// PartyId is party_id.
	PartyId types.CiString3
}

// ReadOwner returns the owner in the first segments of a path, which are at
// least [OwnerSegments]. It joins the errors of [request.Read]. The section is
// the one that lists the parameters.
func ReadOwner(section string, segments []string) (Owner, error) {
	countryCode, countryErr := request.Read(
		section, countryCodeParameter(segments[countryCodeSegment]),
		types.NewCiString2,
	)
	partyId, partyErr := request.Read(
		section, partyIdParameter(segments[partyIdSegment]),
		types.NewCiString3,
	)

	return Owner{CountryCode: countryCode, PartyId: partyId},
		errors.Join(countryErr, partyErr)
}

// Parameters returns the segments that name the owner.
func (o Owner) Parameters() []request.Parameter {
	return []request.Parameter{
		countryCodeParameter(o.CountryCode.Value()),
		partyIdParameter(o.PartyId.Value()),
	}
}

// Match joins the errors of [request.Match] for the owner in the body of a
// request. The section is the one that lists the parameters.
func (o Owner) Match(section string, inBody Owner) error {
	return errors.Join(
		request.Match(
			countryCodeName, ciString2Type, section,
			o.CountryCode, inBody.CountryCode,
		),
		request.Match(
			partyIdName, ciString3Type, section, o.PartyId, inBody.PartyId,
		),
	)
}

// MatchFields joins the errors of [MatchField] for the country_code and the
// party_id in the body of a PATCH.
func (o Owner) MatchFields(section string, body Fields) error {
	return errors.Join(
		MatchField(section, request.Field{
			Name: countryCodeName, Type: ciString2Type,
			Value: body.Field(countryCodeName),
		}, o.CountryCode, types.NewCiString2),
		MatchField(section, request.Field{
			Name: partyIdName, Type: ciString3Type,
			Value: body.Field(partyIdName),
		}, o.PartyId, types.NewCiString3),
	)
}

func countryCodeParameter(value string) request.Parameter {
	return request.Parameter{
		Name: countryCodeName, Type: ciString2Type, Value: value,
	}
}

func partyIdParameter(value string) request.Parameter {
	return request.Parameter{
		Name: partyIdName, Type: ciString3Type, Value: value,
	}
}
