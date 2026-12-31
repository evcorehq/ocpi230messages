package tokens

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	tokenUidName     = "token_uid"
	authorizeSegment = "authorize"
	authorizeSection = "Tokens, Sender Interface, POST Method"
)

// PostAuthorizeFields holds the fields of a [PostAuthorize].
type PostAuthorizeFields struct {
	// TokenUid is token_uid, required: "Token.uid of the Token for which
	// authorization is requested."
	TokenUid types.CiString36
	// Type is type: "Token.type of the Token for which this authorization is."
	// If it is empty, the URL does not have it, and it means RFID.
	Type types.TokenType
	// LocationReferences is the "Location and EVSEs for which the Token is
	// requested to be authorized", or nil.
	LocationReferences *types.LocationReferences
}

// PostAuthorize is the request of a CPO to "Do a 'real-time' authorization
// request to the eMSP system", on the Sender Interface. The response holds a
// [types.AuthorizationInfo].
//
// An eMSP that does not know the Token answers with the HTTP status 404 and the
// OCPI status 2004, without data. If it needs the LocationReferences and they
// are missing, it answers with the OCPI status 2002.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Sender Interface, POST Method.
type PostAuthorize struct {
	typeParameter

	tokenUid types.CiString36
	// object holds the LocationReferences if there is a body.
	object ocpi230http.Decoded[types.LocationReferences]
	body   json.RawMessage
}

// NewPostAuthorize creates a [PostAuthorize]. It returns a
// [*types.ValidationError] that wraps [types.ErrEmptyValue] if TokenUid is
// empty, and the errors of ocpi230http.Encode for the LocationReferences.
func NewPostAuthorize(fields PostAuthorizeFields) (PostAuthorize, error) {
	var (
		object  ocpi230http.Decoded[types.LocationReferences]
		body    json.RawMessage
		bodyErr error
	)

	if fields.LocationReferences != nil {
		object.Value = *fields.LocationReferences
		body, bodyErr = ocpi230http.Encode(object.Value)
	}

	err := errors.Join(
		request.Require(
			authorizeSection, tokenParameter(fields.TokenUid.Value()),
		),
		bodyErr,
	)
	if err != nil {
		return PostAuthorize{}, err
	}

	return PostAuthorize{
		typeParameter: typeParameter(fields.Type), tokenUid: fields.TokenUid,
		object: object, body: body,
	}, nil
}

// Method returns "POST".
func (PostAuthorize) Method() string { return http.MethodPost }

// TokenUid returns the parameter token_uid.
func (p PostAuthorize) TokenUid() types.CiString36 { return p.tokenUid }

// LocationReferences returns the LocationReferences in the body, or nil if the
// request has no body.
func (p PostAuthorize) LocationReferences() *types.LocationReferences {
	if p.body == nil {
		return nil
	}

	return &p.object.Value
}

// Unknown returns the fields of a received body that the spec does not name.
func (p PostAuthorize) Unknown() []ocpi230http.UnknownField {
	return slices.Clone(p.object.Unknown)
}

// URL returns the URL of the request. See [Request].
func (p PostAuthorize) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, []request.Parameter{
		tokenParameter(p.tokenUid.Value()),
		{Name: authorizeSegment, Type: "", Value: authorizeSegment},
	}, p.query())
}

// Body returns the JSON of the LocationReferences, or nil. For a request that
// was received, it is the JSON as received.
func (p PostAuthorize) Body() json.RawMessage { return slices.Clone(p.body) }

func (PostAuthorize) sealed() {}

// tokenParameter returns the parameter token_uid.
func tokenParameter(value string) request.Parameter {
	return request.Parameter{
		Name: tokenUidName, Type: "CiString(36)", Value: value,
	}
}
