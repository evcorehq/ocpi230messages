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
	newDateField    = `"last_updated":"` + newDate + `"`

	evseJSON = `{"uid":"3256","status":"AVAILABLE","connectors":[{` +
		`"id":"1","standard":"IEC_62196_T2","format":"SOCKET",` +
		`"power_type":"AC_3_PHASE","max_voltage":230,"max_amperage":32,` +
		`"last_updated":"2019-06-24T12:39:09Z"}],` +
		`"floor_level":"1","last_updated":"2019-06-24T12:39:09Z"}`
	statusJSON = `{"status":"CHARGING",` + newDateField + `}`
)

// storedEVSE returns the EVSE that the Receiver has.
func storedEVSE(tb testing.TB) types.EVSE {
	tb.Helper()

	return decoded(tb, evseJSON)
}

// decoded returns the EVSE in text.
func decoded(tb testing.TB, text string) types.EVSE {
	tb.Helper()

	found, err := ocpi230http.Decode[types.EVSE]([]byte(text))
	if err != nil {
		tb.Fatal(err)
	}

	return found.Value
}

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

func TestPatch_ChangesOnlyItsFields(t *testing.T) {
	t.Parallel()

	stored := storedEVSE(t)
	patch := newPatch(t, statusJSON)

	got, err := patch.Apply(stored)
	if err != nil {
		t.Fatal(err)
	}

	if got.Value.Status() != types.StatusCharging ||
		got.Value.LastUpdated() != patch.LastUpdated() ||
		patch.LastUpdated().String() != newDate {
		t.Errorf("got %v", got.Value)
	}

	if got.Value.Uid() != stored.Uid() ||
		!reflect.DeepEqual(got.Value.FloorLevel(), stored.FloorLevel()) ||
		!reflect.DeepEqual(got.Value.Connectors(), stored.Connectors()) {
		t.Errorf("got %v, want the other fields of %v", got.Value, stored)
	}

	if !reflect.DeepEqual(stored, storedEVSE(t)) {
		t.Errorf("the stored EVSE changed to %v", stored)
	}

	if string(patch.Body()) != statusJSON {
		t.Errorf("got the body %s", patch.Body())
	}
}

func TestPatch_NullDoesNotChangeAField(t *testing.T) {
	t.Parallel()

	patch := newPatch(t, `{"status":null,"floor_level":null,`+newDateField+`}`)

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

	got, err := patch.Apply(storedEVSE(t))
	if err != nil {
		t.Fatal(err)
	}

	if got.Value.Status() != types.StatusAvailable ||
		got.Value.FloorLevel() == nil {
		t.Errorf("got %v", got.Value)
	}
}

func TestPatch_ReplacesAWholeList(t *testing.T) {
	t.Parallel()

	stored := storedEVSE(t)
	first := newPatch(t, `{"capabilities":["RESERVABLE"],`+newDateField+`}`)
	second := newPatch(t, `{"capabilities":["UNLOCK_CAPABLE"],`+
		newDateField+`}`)

	for _, patch := range []ocpi230messages.Patch[types.EVSE]{first, second} {
		got, err := patch.Apply(stored)
		if err != nil {
			t.Fatal(err)
		}

		stored = got.Value
	}

	want := []types.Capability{types.CapabilityUnlockCapable}
	if got := stored.Capabilities(); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPatch_ReturnsUnknownFields(t *testing.T) {
	t.Parallel()

	got, err := newPatch(t, `{"vendor":"<a>&b",`+newDateField+`}`).
		Apply(storedEVSE(t))
	if err != nil {
		t.Fatal(err)
	}

	want := []ocpi230http.UnknownField{
		{Path: "vendor", Value: []byte(`"<a>&b"`)},
	}
	if !reflect.DeepEqual(got.Unknown, want) {
		t.Errorf("got %v, want %v", got.Unknown, want)
	}
}

func TestPatch_RefusesAResultThatIsNotValid(t *testing.T) {
	t.Parallel()

	stored := storedEVSE(t)

	got, err := newPatch(t, `{"connectors":[],"floor_level":12,`+
		newDateField+`}`).Apply(stored)
	if err == nil || !reflect.DeepEqual(
		got, ocpi230http.Decoded[types.EVSE]{},
	) {
		t.Errorf("got %v, %v", got, err)
	}

	if len(types.ValidationErrors(err)) == 0 {
		t.Errorf("got %v, want a ValidationError", err)
	}

	if !reflect.DeepEqual(stored, storedEVSE(t)) {
		t.Errorf("the stored EVSE changed to %v", stored)
	}

	_, err = newPatch(t, statusJSON).Apply(types.EVSE{})
	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("got %v for an EVSE that was never set", err)
	}
}

func TestNewPatch_Refuses(t *testing.T) {
	t.Parallel()

	for body, want := range map[string]error{
		"":                           ocpi230http.ErrInvalidJSON,
		"{":                          ocpi230http.ErrInvalidJSON,
		"{\"status\":\"\xff\"}":      ocpi230http.ErrInvalidJSON,
		"[]":                         types.ErrInvalidValue,
		"null":                       types.ErrInvalidValue,
		`{}`:                         types.ErrEmptyValue,
		`{"last_updated":null}`:      types.ErrEmptyValue,
		`{"last_updated":1}`:         types.ErrInvalidValue,
		`{"last_updated":"tuesday"}`: types.ErrInvalidValue,
	} {
		got, err := ocpi230messages.NewPatch[types.EVSE]([]byte(body))
		if !errors.Is(err, want) || !reflect.DeepEqual(
			got, ocpi230messages.Patch[types.EVSE]{},
		) {
			t.Errorf("%q: got %v, %v, want %v", body, got, err, want)
		}
	}

	_, err := ocpi230messages.NewPatch[types.EVSE]([]byte("{}"))

	faults := types.ValidationErrors(err)
	if len(faults) != 1 || faults[0].Field != lastUpdatedName {
		t.Errorf("got %v, want one error for %s", err, lastUpdatedName)
	}
}

// FuzzNewPatch checks that a patch that NewPatch accepts is the same after it
// is read again, and that an EVSE that Apply returns is valid.
func FuzzNewPatch(f *testing.F) {
	for _, seed := range []string{
		statusJSON, evseJSON, "{}", "[]", `{"last_updated":1}`,
		`{"connectors":[],"":null,` + newDateField + `}`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, body []byte) {
		patch, err := ocpi230messages.NewPatch[types.EVSE](body)
		if err != nil {
			if !errors.Is(err, ocpi230http.ErrInvalidJSON) &&
				!errors.Is(err, types.ErrEmptyValue) &&
				!errors.Is(err, types.ErrInvalidValue) {
				t.Errorf("got %v", err)
			}

			return
		}

		if again := newPatch(t, string(patch.Body())); !reflect.DeepEqual(
			again, patch,
		) {
			t.Errorf("got %v, want %v", again, patch)
		}

		checkApplied(t, patch)
	})
}

// checkApplied checks that Apply gives an EVSE that can be sent, or a fault.
func checkApplied(t *testing.T, patch ocpi230messages.Patch[types.EVSE]) {
	t.Helper()

	got, err := patch.Apply(storedEVSE(t))
	if err != nil {
		if len(types.ValidationErrors(err)) == 0 {
			t.Errorf("got %v, want a ValidationError", err)
		}

		return
	}

	_, err = ocpi230http.Encode(got.Value)
	if err != nil {
		t.Errorf("the result is not valid: %v", err)
	}
}

// BenchmarkPatchApply changes the status of an EVSE, the most frequent update.
func BenchmarkPatchApply(b *testing.B) {
	stored, patch := storedEVSE(b), newPatch(b, statusJSON)

	for b.Loop() {
		_, err := patch.Apply(stored)
		if err != nil {
			b.Fatal(err)
		}
	}
}
