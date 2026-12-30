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
	noFaults    = 0
	gotFormat   = "got %v"
	wantFormat  = "got %v, want %v"
	faultFormat = "got %v, want a ValidationError"

	lastUpdatedName = "last_updated"
	newDate         = "2026-12-30T08:00:00Z"
	// dateEnd is the end of a patch: its last_updated.
	dateEnd = `"last_updated":"` + newDate + `"}`

	evseJSON = `{"uid":"3256","status":"AVAILABLE","connectors":[{` +
		`"id":"1","standard":"IEC_62196_T2","format":"SOCKET",` +
		`"power_type":"AC_3_PHASE","max_voltage":230,"max_amperage":32,` +
		`"last_updated":"2019-06-24T12:39:09Z"}],` +
		`"floor_level":"1","last_updated":"2019-06-24T12:39:09Z"}`
	// privateJSON is a Location that only the owner of a Token may see.
	privateJSON = `{"country_code":"BE","party_id":"BEC","id":"LOC1",` +
		`"publish":false,"publish_allowed_to":[{"visual_number":"1",` +
		`"issuer":"BEC"}],"address":"F.Rooseveltlaan 3A","city":"Gent",` +
		`"country":"BEL","coordinates":{"latitude":"51.047599",` +
		`"longitude":"3.729944"},"time_zone":"Europe/Brussels",` +
		`"last_updated":"2019-06-24T12:39:09Z"}`
	statusJSON = `{"status":"CHARGING",` + dateEnd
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
		t.Errorf(gotFormat, got.Value)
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

	got, err := patch.Apply(storedEVSE(t))
	if err != nil {
		t.Fatal(err)
	}

	if got.Value.Status() != types.StatusAvailable ||
		got.Value.FloorLevel() == nil {
		t.Errorf(gotFormat, got.Value)
	}
}

func TestPatch_ReplacesAWholeList(t *testing.T) {
	t.Parallel()

	stored := storedEVSE(t)
	first := newPatch(t, `{"capabilities":["RESERVABLE"],`+dateEnd)
	second := newPatch(t, `{"capabilities":["UNLOCK_CAPABLE"],`+dateEnd)

	for _, patch := range []ocpi230messages.Patch[types.EVSE]{first, second} {
		got, err := patch.Apply(stored)
		if err != nil {
			t.Fatal(err)
		}

		stored = got.Value
	}

	want := []types.Capability{types.CapabilityUnlockCapable}
	if got := stored.Capabilities(); !slices.Equal(got, want) {
		t.Errorf(wantFormat, got, want)
	}
}

func TestPatch_ReturnsUnknownFields(t *testing.T) {
	t.Parallel()

	got, err := newPatch(t, `{"vendor":"<a>&b",`+dateEnd).
		Apply(storedEVSE(t))
	if err != nil {
		t.Fatal(err)
	}

	want := []ocpi230http.UnknownField{
		{Path: "vendor", Value: []byte(`"<a>&b"`)},
	}
	if !reflect.DeepEqual(got.Unknown, want) {
		t.Errorf(wantFormat, got.Unknown, want)
	}
}

func TestPatch_RefusesAResultThatIsNotValid(t *testing.T) {
	t.Parallel()

	stored := storedEVSE(t)

	patch := newPatch(t, `{"connectors":[],"floor_level":12,`+dateEnd)

	got, err := patch.Apply(stored)
	if !reflect.DeepEqual(
		got.Value, types.EVSE{},
	) || got.Unknown != nil {
		t.Errorf("got %v, %v", got, err)
	}

	if len(types.ValidationErrors(err)) == noFaults {
		t.Errorf(faultFormat, err)
	}

	if !reflect.DeepEqual(stored, storedEVSE(t)) {
		t.Errorf("the stored EVSE changed to %v", stored)
	}

	_, err = newPatch(t, statusJSON).Apply(types.EVSE{})
	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("got %v for an EVSE that was never set", err)
	}
}

// The patch is right on its own: it breaks a rule with a field that it does not
// change.
func TestPatch_ChecksTheRulesBetweenFields(t *testing.T) {
	t.Parallel()

	stored, err := ocpi230http.Decode[types.Location]([]byte(privateJSON))
	if err != nil {
		t.Fatal(err)
	}

	patch, err := ocpi230messages.NewPatch[types.Location](
		[]byte(`{"publish":true,` + dateEnd),
	)
	if err != nil {
		t.Fatal(err)
	}

	got, err := patch.Apply(stored.Value)
	if !reflect.DeepEqual(got.Value, types.Location{}) ||
		!errors.Is(err, types.ErrInvalidValue) {
		t.Errorf("got %v, %v", got, err)
	}

	if !slices.EqualFunc(
		types.ValidationErrors(err), []string{"publish_allowed_to"},
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field
		},
	) {
		t.Errorf("got %v, want one error for publish_allowed_to", err)
	}

	if stored.Value.Publish() {
		t.Error("the stored Location is published")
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
// is read again, and that an EVSE that Apply returns is valid.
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
			t.Errorf(wantFormat, again, patch)
		}

		checkApplied(t, patch)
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

// checkApplied checks that Apply gives an EVSE that can be sent, or a fault.
func checkApplied(t *testing.T, patch ocpi230messages.Patch[types.EVSE]) {
	t.Helper()

	got, err := patch.Apply(storedEVSE(t))
	if err != nil {
		if len(types.ValidationErrors(err)) == noFaults {
			t.Errorf(faultFormat, err)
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
