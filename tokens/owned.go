package tokens

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230messages/internal/receiver"
	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const getSection = "Tokens, Receiver Interface, GET Method"

// target is the Token that a request to the Receiver Interface names, without
// its type.
type target struct {
	owner    receiver.Owner
	tokenUid types.CiString36
}

// readTarget returns the target in segments, which are targetSegments.
func readTarget(section string, segments []string) (target, error) {
	owner, ownerErr := receiver.ReadOwner(section, segments)
	tokenUid, tokenErr := request.Read(
		section, tokenParameter(segments[receiver.OwnerSegments]),
		types.NewCiString36,
	)

	return target{owner: owner, tokenUid: tokenUid},
		errors.Join(ownerErr, tokenErr)
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.owner.CountryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.owner.PartyId }

// TokenUid returns the parameter token_uid.
func (t target) TokenUid() types.CiString36 { return t.tokenUid }

// parameters returns every segment of the URL.
func (t target) parameters() []request.Parameter {
	return append(t.owner.Parameters(), tokenParameter(t.tokenUid.Value()))
}

func (target) sealed() {}

// GetTokenFields holds the fields of a [GetToken].
type GetTokenFields struct {
	// CountryCode is country_code, required: "Country code of the eMSP
	// requesting this GET from the CPO system."
	CountryCode types.CiString2
	// PartyId is party_id, required: "Party ID (Provider ID) of the eMSP
	// requesting this GET from the CPO system."
	PartyId types.CiString3
	// TokenUid is token_uid, required: "Token.uid of the Token object to
	// retrieve."
	TokenUid types.CiString36
	// Type is type: "Token.type of the Token to retrieve." If it is empty, the
	// URL does not have it, and it means RFID.
	Type types.TokenType
}

// GetToken is the request of an eMSP for one of its Tokens in the CPO system,
// on the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Receiver Interface, GET Method.
type GetToken struct {
	target
	typeParameter
}

// NewGetToken creates a [GetToken]. It returns an error that joins one
// [*types.ValidationError] for each fault. A required parameter that is empty
// wraps [types.ErrEmptyValue]. A Type that [types.ParseTokenType] refuses wraps
// [types.ErrInvalidValue].
func NewGetToken(fields GetTokenFields) (GetToken, error) {
	named := target{
		owner: receiver.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		tokenUid: fields.TokenUid,
	}

	kind, typeErr := newType(getSection, fields.Type)

	err := errors.Join(
		request.Require(getSection, named.parameters()...), typeErr,
	)
	if err != nil {
		return GetToken{}, err
	}

	return GetToken{target: named, typeParameter: kind}, nil
}

// Method returns "GET".
func (GetToken) Method() string { return http.MethodGet }

// URL returns the URL of the request. See [Request].
func (g GetToken) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, g.parameters(), g.query())
}

// Body returns nil: a GET request has no body.
func (GetToken) Body() json.RawMessage { return nil }

// readGetToken creates a GetToken from a request that was received.
func readGetToken(segments []string, query url.Values) (GetToken, error) {
	named, pathErr := readTarget(getSection, segments)
	kind, typeErr := readType(getSection, query)

	return GetToken{target: named, typeParameter: kind},
		errors.Join(pathErr, typeErr)
}
