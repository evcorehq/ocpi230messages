//go:build !functional && !integration

package receiver_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages/internal/receiver"
	"github.com/evcorehq/ocpi230messages/internal/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	section = "Sessions, Receiver Interface, PUT Method"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
	countryCode     = "BE"
	partyId         = "BEC"
)

// errBody is the fault that ocpi230messages.NewPatch found in a body.
var errBody = errors.New("the body has no last_updated")

// newOwner returns the owner in a path.
func newOwner(t *testing.T, segments ...string) receiver.Owner {
	t.Helper()

	owner, err := receiver.ReadOwner(section, segments)
	if err != nil {
		t.Fatal(err)
	}

	return owner
}

// checkFaults checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFaults(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel) &&
				fault.Section == section
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

func TestOwner_ReadsItsParameters(t *testing.T) {
	t.Parallel()

	got := newOwner(t, countryCode, partyId, "LOC1").Parameters()
	want := []request.Parameter{
		{Name: countryCodeName, Type: "CiString(2)", Value: countryCode},
		{Name: partyIdName, Type: "CiString(3)", Value: partyId},
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	_, err := receiver.ReadOwner(section, []string{"", ""})
	checkFaults(t, err, types.ErrEmptyValue, countryCodeName, partyIdName)
}

func TestOwner_Match(t *testing.T) {
	t.Parallel()

	owner := newOwner(t, countryCode, partyId)

	err := owner.Match(section, newOwner(t, "be", "bec"))
	if err != nil {
		t.Errorf("got %v for another case", err)
	}

	err = owner.Match(section, newOwner(t, "NL", "TNM"))
	checkFaults(t, err, types.ErrInvalidValue, countryCodeName, partyIdName)
}

func TestOwner_MatchFields(t *testing.T) {
	t.Parallel()

	owner := newOwner(t, countryCode, partyId)

	for body, faults := range map[string][]string{
		`{}`:                                     nil,
		`{"country_code":null}`:                  nil,
		`{"country_code":"be","party_id":"bec"}`: nil,
		`{"country_code":"NL","party_id":"TNM"}`: {
			countryCodeName, partyIdName,
		},
		`{"country_code":1}`: {countryCodeName},
	} {
		fields := receiver.RefusedFields([]byte(body), errBody)
		err := owner.MatchFields(section, fields)
		checkFaults(t, err, types.ErrInvalidValue, faults...)
	}
}

func TestRefusedFields_NeedsAnObjectThatWasRefused(t *testing.T) {
	t.Parallel()

	object := json.RawMessage(`{"country_code":"NL"}`)

	for _, got := range []receiver.RawFields{
		receiver.RefusedFields(object, nil),
		receiver.RefusedFields(object, ocpi230http.ErrInvalidJSON),
		receiver.RefusedFields(json.RawMessage(`[]`), errBody),
	} {
		if got != nil {
			t.Errorf("got %v, want nil", got)
		}
	}
}
