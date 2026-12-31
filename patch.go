package ocpi230messages

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"unicode/utf8"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	invalidJSON = "%w: %w"

	lastUpdatedName = "last_updated"
	periodsName     = "charging_periods"
	// bracket is the length of the "[" or the "]" of a JSON array.
	bracket      = 1
	noValues     = 0
	patchSection = "Transport and format, PATCH"
	// lastUpdatedSection is the same in each module that has a PATCH.
	lastUpdatedSection = "Receiver Interface, PATCH Method"
)

// errNotUTF8 is the cause of an [ocpi230http.ErrInvalidJSON]. RFC 8259, section
// 8.1, requires UTF-8, and encoding/json does not check it.
var errNotUTF8 = errors.New("the text is not valid UTF-8")

// Patchable lists the classes that a [Patch] can change.
type Patchable interface {
	types.Location | types.EVSE | types.Connector | types.Session |
		types.Token
}

// Patch is the body of a PATCH request: the fields of an object T that change.
//
// It holds the fields as JSON. The rules between the fields of T are about the
// whole object, so [Patch.Apply] checks them on the result.
//
// A field that is null is the same as a field that is missing: it does not
// change. The spec treats both alike (Terminology, Cardinality), and says that
// PATCH "is not suitable to remove information shared earlier".
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, PATCH.
type Patch[T Patchable] struct {
	fields      map[string]json.RawMessage
	lastUpdated types.DateTime
	body        json.RawMessage
}

// NewPatch reads body, the JSON object with the fields that change.
//
// It returns an error that wraps [ocpi230http.ErrInvalidJSON] if body is not
// valid JSON or is empty. Otherwise it returns a [*types.ValidationError] that
// wraps:
//   - [types.ErrEmptyValue] if last_updated is missing, null or empty: "Any
//     request to the PATCH method SHALL contain the last_updated field."
//   - [types.ErrInvalidValue] if last_updated is not a DateTime, or if body is
//     not a JSON object.
//
// It does not check the other fields. [Patch.Apply] does.
func NewPatch[T Patchable](body json.RawMessage) (Patch[T], error) {
	fields, err := readFields(body)
	if err != nil {
		return Patch[T]{}, err
	}

	lastUpdated, err := request.ReadText(
		lastUpdatedSection, request.Field{
			Name: lastUpdatedName, Type: "DateTime",
			Value: fields[lastUpdatedName],
		}, types.NewDateTime,
	)
	if err != nil {
		return Patch[T]{}, err
	}

	return Patch[T]{
		fields: fields, lastUpdated: lastUpdated, body: slices.Clone(body),
	}, nil
}

// Body returns the JSON of the patch, exactly as [NewPatch] got it.
func (p Patch[T]) Body() json.RawMessage { return slices.Clone(p.body) }

// LastUpdated returns the field last_updated. The Receiver also sets it on the
// parents of the object.
func (p Patch[T]) LastUpdated() types.DateTime { return p.lastUpdated }

// Field returns the JSON value of the field name at the top of the patch, or
// nil if the field is missing or null, so if it does not change.
func (p Patch[T]) Field(name string) json.RawMessage {
	value := p.fields[name]
	if string(value) == request.Null {
		return nil
	}

	return slices.Clone(value)
}

// Nulls returns the names of the fields at the top of the patch that are null,
// in the order of the names. They do not change the object. A platform that
// sends them may expect that they remove information.
func (p Patch[T]) Nulls() []string {
	var names []string

	for _, name := range slices.Sorted(maps.Keys(p.fields)) {
		if string(p.fields[name]) == request.Null {
			names = append(names, name)
		}
	}

	return names
}

// Apply returns a copy of stored with the changes of the patch. It does not
// change stored. The Unknown of the result holds the fields of the patch that
// the spec does not name, without the space in their JSON.
//
// A field of the patch replaces the whole field of the object, also when it is
// a list or an object. The spec defines no way to change a part of one.
//
// The charging_periods of a Session are the exception: "this SHALL be processed
// as a request to add all the ChargingPeriod objects to the existing Session
// object". An empty list changes nothing. So do not apply the same patch twice:
// the second time adds the same periods again.
//
// It returns the errors of [ocpi230http.Encode] for stored, and those of
// [ocpi230http.Decode] for the result.
func (p Patch[T]) Apply(stored T) (ocpi230http.Decoded[T], error) {
	encoded, err := ocpi230http.Encode(stored)
	if err != nil {
		return ocpi230http.Decoded[T]{}, fmt.Errorf(
			"the stored object: %w", err,
		)
	}

	fields, err := readFields(encoded)
	if err != nil {
		return ocpi230http.Decoded[T]{}, err
	}

	periods := fields[periodsName]

	for name, value := range p.fields {
		if string(value) != request.Null {
			fields[name] = value
		}
	}

	if isSession[T]() {
		fields[periodsName] = joinLists(periods, p.Field(periodsName))
	}

	merged, err := writeFields(fields)
	if err != nil {
		return ocpi230http.Decoded[T]{}, err
	}

	return ocpi230http.Decode[T](merged)
}

// isSession reports whether T is a Session.
func isSession[T Patchable]() bool {
	var object T

	_, found := any(object).(types.Session)

	return found
}

// joinLists returns the JSON array with the values of stored and then those of
// added. Each one can be nil, for no values. If added is not an array, it
// returns added, and the check of the whole object refuses it.
func joinLists(stored, added json.RawMessage) json.RawMessage {
	var first, second []json.RawMessage

	if added == nil {
		return stored
	}

	switch {
	case json.Unmarshal(added, &second) != nil:
		return added
	case len(second) == noValues:
		return stored
	case json.Unmarshal(stored, &first) != nil, len(first) == noValues:
		return added
	default:
		// Without the "]" of stored and the "[" of added.
		return slices.Concat(
			stored[:len(stored)-bracket], []byte(","), added[bracket:],
		)
	}
}

// readFields returns the fields of the JSON object in body.
func readFields(body json.RawMessage) (map[string]json.RawMessage, error) {
	if !utf8.Valid(body) {
		return nil, fmt.Errorf(
			invalidJSON, ocpi230http.ErrInvalidJSON, errNotUTF8,
		)
	}

	var raw json.RawMessage

	err := json.Unmarshal(body, &raw)
	if err != nil {
		return nil, fmt.Errorf(invalidJSON, ocpi230http.ErrInvalidJSON, err)
	}

	var fields map[string]json.RawMessage

	// JSON null gives no error and no fields.
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, &types.ValidationError{
			Field: "", Type: "PATCH body", Value: string(raw),
			Rule:    "the value must be a JSON object",
			Section: patchSection, Err: types.ErrInvalidValue,
		}
	}

	return fields, nil
}

// writeFields returns the JSON object with fields. It does not escape "<", ">"
// and "&", which json.Marshal does.
func writeFields(fields map[string]json.RawMessage) (json.RawMessage, error) {
	var text bytes.Buffer

	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(fields)
	if err != nil {
		return nil, fmt.Errorf("write the patched object: %w", err)
	}

	return text.Bytes(), nil
}
