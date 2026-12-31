//go:build !functional && !integration

package ocpi230messages_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	types "github.com/evcorehq/ocpi230types"
)

const (
	firstDate  = "2020-03-09T10:17:09Z"
	secondDate = "2020-03-09T10:32:09Z"
	thirdDate  = "2020-03-09T10:47:09Z"

	periodStart = `{"start_date_time":"`
	periodEnd   = `","dimensions":[{"type":"TIME","volume":0.25}]}`

	firstPeriod  = periodStart + firstDate + periodEnd
	secondPeriod = periodStart + secondDate + periodEnd
	thirdPeriod  = periodStart + thirdDate + periodEnd

	// noPeriodsJSON is a Session, without the end of its JSON object.
	noPeriodsJSON = `{"country_code":"NL","party_id":"STK","id":"101",` +
		`"start_date_time":"2020-03-09T10:17:09Z","kwh":0,"cdr_token":{` +
		`"country_code":"NL","party_id":"TST","uid":"123abc","type":"RFID",` +
		`"contract_id":"NL-TST-C12345678-S"},"auth_method":"WHITELIST",` +
		`"location_id":"LOC1","evse_uid":"3256","connector_id":"1",` +
		`"currency":"EUR","status":"ACTIVE",` +
		`"last_updated":"2020-03-09T10:17:09Z"`
	onePeriodJSON = noPeriodsJSON + `,"charging_periods":[` + firstPeriod + `]`
)

// applyToSession returns the Session in stored after the patch in body, and the
// error of Apply.
func applyToSession(
	t *testing.T, stored, body string,
) (types.Session, error) {
	t.Helper()

	session, err := ocpi230http.Decode[types.Session]([]byte(stored + "}"))
	if err != nil {
		t.Fatal(err)
	}

	patch, err := ocpi230messages.NewPatch[types.Session]([]byte(body))
	if err != nil {
		t.Fatal(err)
	}

	got, err := patch.Apply(session.Value)
	if err != nil {
		return got.Value, fmt.Errorf("apply the patch: %w", err)
	}

	return got.Value, nil
}

func TestPatch_AddsChargingPeriods(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		stored, body string
		want         []string
	}{
		{onePeriodJSON, `{`, []string{firstDate}},
		{onePeriodJSON, `{"charging_periods":null,`, []string{firstDate}},
		{onePeriodJSON, `{"charging_periods":[],`, []string{firstDate}},
		{
			onePeriodJSON,
			`{"charging_periods":[` + secondPeriod + `,` + thirdPeriod + `],`,
			[]string{firstDate, secondDate, thirdDate},
		},
		{noPeriodsJSON, `{"charging_periods":[],`, nil},
		{
			noPeriodsJSON, `{"charging_periods":[` + secondPeriod + `],`,
			[]string{secondDate},
		},
	} {
		got, err := applyToSession(t, test.stored, test.body+dateEnd)

		starts := make([]string, noFaults, len(got.ChargingPeriods()))
		for _, period := range got.ChargingPeriods() {
			starts = append(starts, period.StartDateTime().String())
		}

		if err != nil || !slices.Equal(starts, test.want) {
			t.Errorf("got %v, %v, want %v", starts, err, test.want)
		}
	}
}

func TestPatch_RefusesChargingPeriodsThatAreNotValid(t *testing.T) {
	t.Parallel()

	for _, periods := range []string{`"x"`, `{}`, `[1]`, `[{}]`} {
		_, err := applyToSession(
			t, onePeriodJSON, `{"charging_periods":`+periods+`,`+dateEnd,
		)
		if len(types.ValidationErrors(err)) == noFaults {
			t.Errorf("%s: got %v, want a fault", periods, err)
		}
	}
}
