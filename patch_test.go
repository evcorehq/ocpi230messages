//go:build !functional && !integration

package ocpi230messages_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	types "github.com/evcorehq/ocpi230types"
)

const (
	lastUpdatedName = "last_updated"
	newDate         = "2026-12-30T08:00:00Z"
	// dateEnd is the end of a patch: its last_updated.
	dateEnd = `"last_updated":"` + newDate + `"}`

	evseJSON = `{"uid":"3256","status":"AVAILABLE","connectors":[{` +
		`"id":"1","standard":"IEC_62196_T2","format":"SOCKET",` +
		`"power_type":"AC_3_PHASE","max_voltage":230,"max_amperage":32,` +
		`"last_updated":"2019-06-24T12:39:09Z"}],` +
		`"floor_level":"1","last_updated":"2019-06-24T12:39:09Z"}`
	statusJSON = `{"status":"CHARGING",` + dateEnd
)

// newPatch returns the patch in body.
func newPatch(
	tb testing.TB, body string,
) ocpi230messages.Patch[types.EVSE] {
	tb.Helper()

	patch, err := ocpi230messages.NewPatch[types.EVSE]([]byte(body))
	if err != nil {
		tb.Fatal(err)
	}

	return patch
}

func TestPatch_NullDoesNotChangeAField(t *testing.T) {
	t.Parallel()

	patch := newPatch(t, `{"status":null,"floor_level":null,`+dateEnd)

	if got := patch.Nulls(); !slices.Equal(
		got, []string{"floor_level", "status"},
	) {
		t.Errorf("got %q", got)
	}

	if patch.Field("status") != nil || patch.Field("uid") != nil {
		t.Error("a field that is null or missing has a value")
	}

	if got := string(patch.Field(lastUpdatedName)); got != `"`+newDate+`"` {
		t.Errorf("got %s", got)
	}

	if patch.LastUpdated().String() != newDate {
		t.Errorf("got %s", patch.LastUpdated())
	}
}

func TestNewPatch_Refuses(t *testing.T) {
	t.Parallel()

	for body, want := range map[string]error{
		"":                           ocpi230http.ErrInvalidJSON,
		"{":                          ocpi230http.ErrInvalidJSON,
		"{\"status\":\"\xff\"}":      ocpi230http.ErrInvalidJSON,
		"{\"last_updated\":\"\"}":    types.ErrEmptyValue,
		"[]":                         types.ErrInvalidValue,
		"null":                       types.ErrInvalidValue,
		`{}`:                         types.ErrEmptyValue,
		`{"last_updated":null}`:      types.ErrEmptyValue,
		`{"last_updated":1}`:         types.ErrInvalidValue,
		`{"last_updated":"tuesday"}`: types.ErrInvalidValue,
	} {
		got, err := ocpi230messages.NewPatch[types.EVSE]([]byte(body))
		checkRefused(t, got, err)

		if !errors.Is(err, want) {
			t.Errorf("%q: got %v, want %v", body, err, want)
		}
	}

	_, err := ocpi230messages.NewPatch[types.EVSE]([]byte("{}"))

	if !slices.EqualFunc(
		types.ValidationErrors(err), []string{lastUpdatedName},
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field
		},
	) {
		t.Errorf("got %v, want one error for %s", err, lastUpdatedName)
	}
}

// FuzzNewPatch checks that a patch that NewPatch accepts is the same after it
// is read again.
func FuzzNewPatch(f *testing.F) {
	for _, seed := range []string{
		statusJSON, evseJSON, "{}", "[]", `{"last_updated":1}`,
		`{"connectors":[],"":null,` + dateEnd,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, body []byte) {
		patch, err := ocpi230messages.NewPatch[types.EVSE](body)
		if err != nil {
			checkRefused(t, patch, err)

			return
		}

		if again := newPatch(t, string(patch.Body())); !reflect.DeepEqual(
			again, patch,
		) {
			t.Errorf("got %v, want %v", again, patch)
		}
	})
}

// checkRefused checks that there is no patch, and that err has a kind that
// NewPatch documents.
func checkRefused(
	t *testing.T, got ocpi230messages.Patch[types.EVSE], err error,
) {
	t.Helper()

	if !reflect.DeepEqual(got, ocpi230messages.Patch[types.EVSE]{}) ||
		!slices.ContainsFunc([]error{
			ocpi230http.ErrInvalidJSON, types.ErrEmptyValue,
			types.ErrInvalidValue,
		}, func(kind error) bool { return errors.Is(err, kind) }) {
		t.Errorf("got %v, %v, want no patch", got, err)
	}
}
