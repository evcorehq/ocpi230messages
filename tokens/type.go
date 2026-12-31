package tokens

import (
	"net/url"

	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	typeName      = "type"
	tokenTypeType = "TokenType"
)

// typeParameter is the parameter type of a URL. It is empty if the URL does not
// have it.
type typeParameter types.TokenType

// newType returns the parameter type for a new request, or an error if the
// receiver could not read it.
func newType(section string, kind types.TokenType) (typeParameter, error) {
	return readType(section, typeParameter(kind).query())
}

// readType returns the parameter type of a query. The section is the one that
// lists it.
func readType(section string, query url.Values) (typeParameter, error) {
	found, err := request.ReadQuery(
		section, typeName, tokenTypeType, query, types.ParseTokenType,
	)

	return typeParameter(found), err
}

// Type returns the parameter type. "Default if omitted: RFID".
func (t typeParameter) Type() types.TokenType {
	if t == "" {
		return types.TokenTypeRFID
	}

	return types.TokenType(t)
}

// query returns the query of the URL. Without a type it has the name alone, so
// that request.URL refuses an endpoint URL with a type.
func (t typeParameter) query() url.Values {
	if t == "" {
		return url.Values{typeName: nil}
	}

	return url.Values{typeName: {string(t)}}
}

// match returns an error if the type in the body is not the type in the URL.
func (t typeParameter) match(section string, inBody types.TokenType) error {
	if inBody == t.Type() {
		return nil
	}

	return &types.ValidationError{
		Field:   typeName,
		Type:    tokenTypeType,
		Value:   inBody.String(),
		Rule:    "the value must be the same as in the URL, or RFID without it",
		Section: section,
		Err:     types.ErrInvalidValue,
	}
}
