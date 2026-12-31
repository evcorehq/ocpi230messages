// Package request holds the code that the packages of the functional modules
// share: it builds and reads the URL of a request, compares the URL with the
// body, and reads a text field of a body.
package request

import (
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"slices"
	"strings"

	types "github.com/evcorehq/ocpi230types"
)

// Null is the JSON value null. A field with it is the same as a field that is
// missing.
const Null = "null"

const (
	separator    = "/"
	queryMark    = "?"
	fragmentMark = "#"
	parameterAnd = "&"
	noSegments   = 0
	noValues     = 0
	oneValue     = 1

	urlType    = "URL"
	urlSection = "Types, URL"
)

// Parameter is a parameter of a request, as the tables of the spec list it.
type Parameter struct {
	// Name is the name in the table, for example "location_id".
	Name string
	// Type is the datatype in the table, for example "CiString(36)".
	Type string
	// Value is the text, not escaped.
	Value string
}

// Text is a type of ocpi230types that holds text and ignores case, such as
// types.CiString36.
type Text[T any] interface {
	Value() string
	Equal(other T) bool
}

// Require returns an error that joins one [*types.ValidationError] for each
// parameter without a value, which wraps [types.ErrEmptyValue]. The section is
// the one that lists the parameters.
func Require(section string, parameters ...Parameter) error {
	var errs []error

	for _, each := range parameters {
		if each.Value == "" {
			errs = append(errs, refused(
				each, "the parameter is required", section,
			))
		}
	}

	return errors.Join(errs...)
}

// URL returns the URL of a request: the endpoint URL, then each segment, then
// the query. There is one "/" before each segment, with or without a "/" at the
// end of the endpoint URL. Without segments the path of the endpoint URL does
// not change.
//
// Each segment is escaped, so a "/" in an identifier does not start a new
// segment. The spec does not say how to escape it. This is the percent-encoding
// of RFC 3986.
//
// It returns an error that joins one [*types.ValidationError] for each value
// that cannot be in a URL:
//   - an endpoint URL that was never set, or an empty segment, wraps
//     [types.ErrEmptyValue].
//   - a segment "." or ".." wraps [types.ErrInvalidValue]. HTTP software
//     removes such a segment, also when it is escaped, so the request would
//     reach another object.
//   - a parameter of the query that the endpoint URL has too wraps
//     [types.ErrInvalidValue]. The receiver could use the wrong value. This is
//     also so for a name in query without values, which the URL does not have.
func URL(
	endpoint types.URL,
	segments []Parameter,
	query url.Values,
) (string, error) {
	base, _, _ := strings.Cut(endpoint.Value(), fragmentMark)
	base, endpointQuery, _ := strings.Cut(base, queryMark)

	err := errors.Join(
		Require(urlSection, Parameter{
			Name: "endpoint", Type: urlType, Value: endpoint.Value(),
		}),
		Require(urlSection, segments...),
		refuseDots(segments),
		refuseRepeats(endpointQuery, query),
	)
	if err != nil {
		return "", err
	}

	var text strings.Builder

	if len(segments) != noSegments {
		base = strings.TrimRight(base, separator)
	}

	text.WriteString(base)

	for _, each := range segments {
		text.WriteString(separator + url.PathEscape(each.Value))
	}

	mark := queryMark

	for _, part := range []string{endpointQuery, query.Encode()} {
		if part != "" {
			text.WriteString(mark + part)

			mark = parameterAnd
		}
	}

	return text.String(), nil
}

// refuseDots returns an error for each segment that is "." or "..".
func refuseDots(segments []Parameter) error {
	var errs []error

	for _, each := range segments {
		if each.Value == "." || each.Value == ".." {
			errs = append(errs, refused(
				each, "a URL cannot have this value as a segment", urlSection,
			))
		}
	}

	return errors.Join(errs...)
}

// refuseRepeats returns an error for each parameter of query that endpointQuery
// has too, in the order of their names.
func refuseRepeats(endpointQuery string, query url.Values) error {
	// A part that is not valid is left out, and the URL keeps it as it is.
	existing, _ := url.ParseQuery(endpointQuery)

	var errs []error

	for _, name := range slices.Sorted(maps.Keys(query)) {
		if existing.Has(name) {
			errs = append(errs, &types.ValidationError{
				Field:   name,
				Type:    "query parameter",
				Value:   existing.Get(name),
				Rule:    "the endpoint URL already has this parameter",
				Section: urlSection,
				Err:     types.ErrInvalidValue,
			})
		}
	}

	return errors.Join(errs...)
}

// Segments returns the segments of path, the escaped part of a URL after the
// endpoint URL. They are still escaped: [Read] reads one. The "/" in front is
// optional. A path that is empty or "/" has no segments.
func Segments(path string) []string {
	path = strings.TrimPrefix(path, separator)
	if path == "" {
		return nil
	}

	return strings.Split(path, separator)
}

// Read returns the value of a segment of a path, created with create. The
// segment is the Value of the parameter, still escaped. The section is the one
// that lists the parameter.
//
// It returns the errors of create with the name of the parameter as their
// field. It also returns a [*types.ValidationError] that wraps:
//   - [types.ErrEmptyValue] if the segment is empty. An empty CiString is
//     valid, but as a segment it names no object.
//   - [types.ErrInvalidValue] if a "%" in the segment starts no escape.
//
//nolint:ireturn // T is a concrete type of ocpi230types.
func Read[T any](
	section string,
	segment Parameter,
	create func(value string) (T, error),
) (T, error) {
	var zero T

	err := Require(section, segment)
	if err != nil {
		return zero, err
	}

	text, err := url.PathUnescape(segment.Value)
	if err != nil {
		// err is left out, because its text holds a part of the value.
		return zero, refused(
			segment, "a % must start an escaped character", urlSection,
		)
	}

	value, err := create(text)
	if err != nil {
		return zero, inField(segment.Name, err)
	}

	return value, nil
}

// ReadQuery returns the value of an optional parameter of a query, created with
// create, or the zero value if the query does not have it. The name, the type
// and the section are those of the table that lists the parameter.
//
// It returns the errors of create with the name of the parameter as their
// field. It also returns a [*types.ValidationError] that wraps:
//   - [types.ErrEmptyValue] if the parameter is there without a value.
//   - [types.ErrInvalidValue] if it is there more than once.
//
//nolint:ireturn // T is a concrete type of ocpi230types.
func ReadQuery[T any](
	section, name, typeName string,
	query url.Values,
	create func(value string) (T, error),
) (T, error) {
	var zero T

	values := query[name]
	found := Parameter{
		Name: name, Type: typeName, Value: strings.Join(values, parameterAnd),
	}

	switch {
	case len(values) == noValues:
		return zero, nil
	case len(values) > oneValue:
		return zero, refused(
			found, "the parameter must be present once", section,
		)
	case found.Value == "":
		return zero, refused(found, "the parameter needs a value", section)
	}

	value, err := create(found.Value)
	if err != nil {
		return zero, inField(name, err)
	}

	return value, nil
}

// Field is a field of a JSON object, as the tables of the spec list it.
type Field struct {
	// Name is the name in the table, for example "last_updated".
	Name string
	// Type is the datatype in the table, for example "DateTime".
	Type string
	// Value is the JSON value without space around it, or nil if the field is
	// missing.
	Value json.RawMessage
}

// ReadText returns the value of a field that is a JSON string, created with
// create. The section is the one that says that the field is required.
//
// It returns the errors of create with the name of the field as their field. It
// also returns a [*types.ValidationError] that wraps:
//   - [types.ErrEmptyValue] if the field is missing or null.
//   - [types.ErrInvalidValue] if the value is not a JSON string.
//
//nolint:ireturn // T is a concrete type of ocpi230types.
func ReadText[T any](
	section string,
	field Field,
	create func(value string) (T, error),
) (T, error) {
	var (
		zero T
		text string
	)

	found := Parameter{Name: field.Name, Type: field.Type, Value: ""}

	if field.Value == nil || string(field.Value) == Null {
		return zero, refused(found, "the field must be present", section)
	}

	if json.Unmarshal(field.Value, &text) != nil {
		found.Value = string(field.Value)

		return zero, refused(found, "the value must be a JSON string", section)
	}

	value, err := create(text)
	if err != nil {
		return zero, inField(field.Name, err)
	}

	return value, nil
}

// Match returns a [*types.ValidationError] that wraps [types.ErrInvalidValue]
// if inBody is not the same as inURL, ignoring case. The field is that of the
// body, and the section is the one that lists the parameter.
//
// It does not compare an inURL without text: such a parameter is already a
// fault of the URL.
func Match[T Text[T]](
	field, typeName, section string,
	inURL, inBody T,
) error {
	if inURL.Value() == "" || inBody.Equal(inURL) {
		return nil
	}

	return &types.ValidationError{
		Field:   field,
		Type:    typeName,
		Value:   inBody.Value(),
		Rule:    "the value must be the same as in the URL",
		Section: section,
		Err:     types.ErrInvalidValue,
	}
}

// refused returns the error for a parameter that breaks rule. It wraps
// [types.ErrEmptyValue] if the parameter has no value.
func refused(parameter Parameter, rule, section string) error {
	sentinel := types.ErrInvalidValue
	if parameter.Value == "" {
		sentinel = types.ErrEmptyValue
	}

	return &types.ValidationError{
		Field:   parameter.Name,
		Type:    parameter.Type,
		Value:   parameter.Value,
		Rule:    rule,
		Section: section,
		Err:     sentinel,
	}
}

// inField returns err, the error for a single value, with field as the field of
// each [*types.ValidationError]. It copies the errors, so err does not change.
func inField(field string, err error) error {
	found := types.ValidationErrors(err)
	errs := make([]error, len(found))

	for index, inner := range found {
		moved := *inner
		moved.Field = field
		errs[index] = &moved
	}

	return errors.Join(errs...)
}
