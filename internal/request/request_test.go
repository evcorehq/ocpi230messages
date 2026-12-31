//go:build !functional && !integration

package request_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	limitName  = "limit"
	offsetName = "offset"

	endpointPath = "/ocpi/cpo/2.3.0/locations"
	endpoint     = "https://www.server.com" + endpointPath
	locationName = "location_id"
	evseName     = "evse_uid"
	typeName     = "type"
	idType       = "CiString(36)"
	locationId   = "LOC1"
	evseUID      = "3256"
	separator    = "/"
	oneSegment   = 1
	firstSegment = 0
	parent       = ".."
	section      = "Locations, GET Object: Request Parameters"
	// hardId holds each character that has a meaning in a URL.
	hardId = `A/b?c%2F d#e&f+g;h=i"`
)

// newURL returns the URL in text.
func newURL(t *testing.T, text string) types.URL {
	t.Helper()

	created, err := types.NewURL(text)
	if err != nil {
		t.Fatal(err)
	}

	return created
}

// newId returns the CiString(36) in text.
func newId(t *testing.T, text string) types.CiString36 {
	t.Helper()

	created, err := types.NewCiString36(text)
	if err != nil {
		t.Fatal(err)
	}

	return created
}

// idOf returns the parameter location_id with the value.
func idOf(value string) request.Parameter {
	return request.Parameter{Name: locationName, Type: idType, Value: value}
}

// checkFaults checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFaults(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel)
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

func TestURL_JoinsTheParts(t *testing.T) {
	t.Parallel()

	page := url.Values{offsetName: {"50"}, limitName: {"100"}}

	for name, test := range map[string]struct {
		endpoint string
		segments []request.Parameter
		query    url.Values
		want     string
	}{
		"object": {
			endpoint,
			[]request.Parameter{idOf(locationId), idOf(evseUID)},
			nil,
			endpoint + "/LOC1/3256",
		},
		"object, endpoint with a slash": {
			endpoint + "/",
			[]request.Parameter{idOf(locationId)},
			nil,
			endpoint + "/LOC1",
		},
		"list": {endpoint, nil, page, endpoint + "?limit=100&offset=50"},
		"list, endpoint with a slash": {
			endpoint + "/", nil, page, endpoint + "/?limit=100&offset=50",
		},
		"list without parameters": {endpoint, nil, nil, endpoint},
		"endpoint with a query": {
			endpoint + "?key=1#top",
			[]request.Parameter{idOf(locationId)},
			page,
			endpoint + "/LOC1?key=1&limit=100&offset=50",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := request.URL(
				newURL(t, test.endpoint), test.segments, test.query,
			)
			if err != nil || got != test.want {
				t.Errorf("got %s, %v, want %s", got, err, test.want)
			}
		})
	}
}

func TestURL_KeepsAnIdentifierInOneSegment(t *testing.T) {
	t.Parallel()

	got, err := throughURL(t, newId(t, hardId))
	if err != nil || got.Value() != hardId {
		t.Errorf("got %q, %v, want %q", got, err, hardId)
	}
}

func TestURL_RefusesDotSegments(t *testing.T) {
	t.Parallel()

	_, err := request.URL(newURL(t, endpoint), []request.Parameter{
		idOf(parent),
		idOf("..."),
		{Name: evseName, Type: idType, Value: "."},
	}, nil)

	checkFaults(t, err, types.ErrInvalidValue, locationName, evseName)
}

func TestURL_RefusesAnEmptySegment(t *testing.T) {
	t.Parallel()

	_, err := request.URL(
		newURL(t, endpoint), []request.Parameter{idOf("")}, nil,
	)

	checkFaults(t, err, types.ErrEmptyValue, locationName)
}

func TestURL_RefusesAParameterThatTheEndpointHas(t *testing.T) {
	t.Parallel()

	query := url.Values{
		limitName: {"50"}, offsetName: {"0"}, "date_to": {"now"},
	}

	_, err := request.URL(
		newURL(t, endpoint+"?offset=9&key=1&limit="), nil, query,
	)

	checkFaults(t, err, types.ErrInvalidValue, limitName, offsetName)
}

func TestURL_NeedsAnEndpoint(t *testing.T) {
	t.Parallel()

	_, err := request.URL(types.URL{}, nil, nil)

	checkFaults(t, err, types.ErrEmptyValue, "endpoint")
}

func TestRequire_ReportsEachMissingParameter(t *testing.T) {
	t.Parallel()

	err := request.Require(
		section, idOf(""), idOf(locationId),
		request.Parameter{Name: evseName, Type: idType, Value: ""},
	)

	checkFaults(t, err, types.ErrEmptyValue, locationName, evseName)

	for _, fault := range types.ValidationErrors(err) {
		if fault.Section != section {
			t.Errorf("got the section %q, want %q", fault.Section, section)
		}
	}
}

func TestSegments(t *testing.T) {
	t.Parallel()

	for path, want := range map[string][]string{
		"":            nil,
		separator:     nil,
		"/LOC1":       {locationId},
		"LOC1/3256":   {locationId, evseUID},
		"/LOC1/":      {locationId, ""},
		"/A%2FB/3256": {"A%2FB", evseUID},
	} {
		if got := request.Segments(path); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}

func TestRead_NamesTheParameter(t *testing.T) {
	t.Parallel()

	for segment, sentinel := range map[string]error{
		"":      types.ErrEmptyValue,
		"%zz":   types.ErrInvalidValue,
		"LOC%":  types.ErrInvalidValue,
		"%C3A9": types.ErrInvalidValue,
	} {
		_, err := request.Read(
			section, idOf(segment), types.NewCiString36,
		)
		checkFaults(t, err, sentinel, locationName)
	}
}

// readType returns the parameter type of the query in text.
func readType(t *testing.T, text string) (types.TokenType, error) {
	t.Helper()

	query, err := url.ParseQuery(text)
	if err != nil {
		t.Fatal(err)
	}

	return request.ReadQuery(
		section, typeName, "TokenType", query, types.ParseTokenType,
	)
}

func TestReadQuery_ReadsAnOptionalParameter(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]types.TokenType{
		"": "", "other=1": "", "type=RFID": types.TokenTypeRFID,
		"type=a%2526": "a%26",
	} {
		got, err := readType(t, text)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v, want %q", text, got, err, want)
		}
	}
}

func TestReadQuery_NamesTheParameter(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]error{
		"type": types.ErrEmptyValue, "type=": types.ErrEmptyValue,
		"type=&type=":         types.ErrInvalidValue,
		"type=RFID&type=RFID": types.ErrInvalidValue,
		"type=%0A":            types.ErrInvalidValue,
	} {
		got, err := readType(t, text)
		if got != "" {
			t.Errorf("%q: got %q, want no value", text, got)
		}

		checkFaults(t, err, want, typeName)
	}
}

func FuzzReadQuery(f *testing.F) {
	f.Add("other=1")
	f.Add("type=a%2526")
	f.Add("type=")
	f.Add("type=&type=")
	f.Add("type=%0A")

	f.Fuzz(func(t *testing.T, text string) {
		query, err := url.ParseQuery(text)
		if err != nil {
			return
		}

		got, err := readType(t, text)
		want, fault := typeIn(query)

		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

		if fault != nil {
			checkFaults(t, err, fault, typeName)

			return
		}

		requireSameType(t, got, err)
	})
}

// requireSameType checks that ReadQuery accepted a type without an error, and
// reads it again after it is written in a query.
func requireSameType(t *testing.T, accepted types.TokenType, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("got %v, want no error", err)
	}

	query := url.Values{}
	if accepted != "" {
		query.Set(typeName, accepted.String())
	}

	again, err := readType(t, query.Encode())
	if err != nil || again != accepted {
		t.Errorf("read %q again, %v, want %q", again, err, accepted)
	}
}

// typeIn returns the value of the parameter type that ReadQuery must return, or
// the error that it must wrap.
func typeIn(query url.Values) (types.TokenType, error) {
	values := query[typeName]
	text := strings.Join(values, "")

	switch {
	case !query.Has(typeName):
		return "", nil
	case !slices.Equal(values, []string{text}):
		return "", types.ErrInvalidValue
	case text == "":
		return "", types.ErrEmptyValue
	}

	value, err := types.ParseTokenType(text)
	if err != nil {
		return "", types.ErrInvalidValue
	}

	return value, nil
}

func TestMatch_IgnoresCase(t *testing.T) {
	t.Parallel()

	const field = "id"

	err := request.Match(
		field, idType, section, newId(t, "loc1"), newId(t, locationId),
	)
	if err != nil {
		t.Error(err)
	}

	err = request.Match(
		field, idType, section, newId(t, locationId), newId(t, "LOC2"),
	)
	checkFaults(t, err, types.ErrInvalidValue, field)
}

// FuzzURL checks that every identifier that URL accepts comes back unchanged
// from its own segment.
func FuzzURL(f *testing.F) {
	for _, seed := range []string{locationId, hardId, parent, "%2E", "//"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value string) {
		created, err := types.NewCiString36(value)
		if err != nil || value == "" || value == "." || value == parent {
			return
		}

		got, err := throughURL(t, created)
		if err != nil || got != created {
			t.Errorf("got %q, %v, want %q", got, err, created)
		}
	})
}

// throughURL puts the identifier in a URL and reads it back.
func throughURL(
	t *testing.T, identifier types.CiString36,
) (types.CiString36, error) {
	t.Helper()

	text, err := request.URL(
		newURL(t, endpoint), []request.Parameter{idOf(identifier.Value())}, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	path := strings.TrimPrefix(parsed.EscapedPath(), endpointPath)

	segments := request.Segments(path)
	if len(segments) != oneSegment {
		t.Fatalf("got the segments %q", segments)
	}

	return request.Read(
		section, idOf(segments[firstSegment]), types.NewCiString36,
	)
}

// FuzzRead checks that Read refuses a segment with the right error and without
// a value, and that it reads an accepted value again when it is escaped.
func FuzzRead(f *testing.F) {
	for _, seed := range []string{locationId, "%2F", "%", "%zz", "é", ""} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, segment string) {
		got, err := request.Read(
			section, idOf(segment), types.NewCiString36,
		)
		if err == nil {
			requireSameRead(t, got)

			return
		}

		want := faultOf(segment)
		if !errors.Is(err, want) || got != (types.CiString36{}) {
			t.Errorf("got %q, %v, want %v", got, err, want)
		}
	})
}

// requireSameRead escapes an accepted value and reads it again.
func requireSameRead(t *testing.T, accepted types.CiString36) {
	t.Helper()

	again, err := request.Read(
		section, idOf(url.PathEscape(accepted.Value())), types.NewCiString36,
	)
	if err != nil || again != accepted {
		t.Errorf("read again: %q, %v, want %q", again, err, accepted)
	}
}

// faultOf returns the sentinel for a segment that Read refuses.
func faultOf(segment string) error {
	if segment == "" {
		return types.ErrEmptyValue
	}

	return types.ErrInvalidValue
}

func TestReadText_NamesTheField(t *testing.T) {
	t.Parallel()

	field := request.Field{Name: "id", Type: idType, Value: []byte(`"LOC1"`)}

	got, err := request.ReadText(section, field, types.NewCiString36)
	if err != nil || got != newId(t, locationId) {
		t.Errorf("got %s, %v", got, err)
	}

	for value, want := range map[string]error{
		"null":    types.ErrEmptyValue,
		"1":       types.ErrInvalidValue,
		`"é"`:     types.ErrInvalidValue,
		`["LOC"]`: types.ErrInvalidValue,
	} {
		field.Value = []byte(value)
		_, err = request.ReadText(section, field, types.NewCiString36)
		checkFaults(t, err, want, field.Name)
	}

	field.Value = nil
	_, err = request.ReadText(section, field, types.NewCiString36)
	checkFaults(t, err, types.ErrEmptyValue, field.Name)
}

// FuzzReadText checks that ReadText refuses a value with a kind that it
// documents, and that it reads an accepted value again as the same value.
func FuzzReadText(f *testing.F) {
	for _, seed := range []string{
		"", request.Null, `""`, `"LOC1"`, `"é"`, "1", `["LOC"]`, `"`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, value []byte) {
		got, err := readId(value)
		if err != nil {
			checkNoText(t, got, err)

			return
		}

		requireSameText(t, got)
	})
}

// requireSameText encodes an accepted value and reads it again.
func requireSameText(t *testing.T, accepted types.CiString36) {
	t.Helper()

	text, err := json.Marshal(accepted.Value())
	if err != nil {
		t.Fatal(err)
	}

	again, err := readId(text)
	if err != nil || again != accepted {
		t.Errorf("read again: %q, %v, want %q", again, err, accepted)
	}
}

// readId reads the JSON value of an identifier with ReadText.
func readId(value []byte) (types.CiString36, error) {
	return request.ReadText(
		section, request.Field{Name: "id", Type: idType, Value: value},
		types.NewCiString36,
	)
}

// checkNoText checks that there is no value, and that err has a kind that
// ReadText documents.
func checkNoText(t *testing.T, got types.CiString36, err error) {
	t.Helper()

	known := errors.Is(err, types.ErrEmptyValue) ||
		errors.Is(err, types.ErrInvalidValue)
	if !known || got != (types.CiString36{}) {
		t.Errorf("got %q, %v, want no value", got, err)
	}
}

func TestMatch_AnEmptyValueIsAnotherValue(t *testing.T) {
	t.Parallel()

	const field = "id"

	empty := types.CiString36{}

	err := request.Match(field, idType, section, newId(t, locationId), empty)
	checkFaults(t, err, types.ErrInvalidValue, field)

	err = request.Match(field, idType, section, empty, newId(t, locationId))
	if err != nil {
		t.Errorf("a parameter that could not be read: got %v", err)
	}
}
