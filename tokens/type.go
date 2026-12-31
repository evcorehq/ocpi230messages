package tokens

import (
	"net/url"

	types "github.com/evcorehq/ocpi230types"
)

const typeName = "type"

// typeParameter is the parameter type of a URL. It is empty if the URL does not
// have it.
type typeParameter types.TokenType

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
