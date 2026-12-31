package receiver

import (
	"encoding/json"
	"errors"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/internal/request"
)

// Fields is the body of a PATCH request, as ocpi230messages.Patch gives it.
type Fields interface {
	// Field returns the JSON value of a field, or nil if it is missing or null.
	Field(name string) json.RawMessage
}

// RawFields holds the fields of a body that ocpi230messages.NewPatch refuses.
type RawFields map[string]json.RawMessage

// RefusedFields returns the fields of a body that ocpi230messages.NewPatch
// refused only for its last_updated, so that the other faults come back too.
// The bodyErr is the error of NewPatch. It returns none for any other body.
func RefusedFields(body json.RawMessage, bodyErr error) RawFields {
	if bodyErr == nil || errors.Is(bodyErr, ocpi230http.ErrInvalidJSON) {
		return nil
	}

	var fields RawFields

	if json.Unmarshal(body, &fields) != nil {
		return nil
	}

	return fields
}

// Field returns the JSON value of a field, or nil if it is missing or null.
func (f RawFields) Field(name string) json.RawMessage {
	if string(f[name]) == request.Null {
		return nil
	}

	return f[name]
}

// MatchField returns an error if the field has a value that is not the same as
// inURL. So a PATCH cannot rename an object. A field without a value is not
// checked. The errors are those of [request.ReadText] and [request.Match].
func MatchField[T request.Text[T]](
	section string,
	field request.Field,
	inURL T,
	create func(value string) (T, error),
) error {
	if field.Value == nil {
		return nil
	}

	inBody, err := request.ReadText(section, field, create)
	if err != nil {
		return err
	}

	return request.Match(field.Name, field.Type, section, inURL, inBody)
}
