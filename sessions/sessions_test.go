//go:build !functional && !integration

package sessions_test

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/sessions"
	types "github.com/evcorehq/ocpi230types"
)

const (
	endpoint = "https://www.server.com/ocpi/2.3.0/sessions"

	dateFromName = "date_from"
	limitName    = "limit"
	date         = "2019-01-28T12:00:00Z"

	slash = "/"
)

// must returns value, or stops the test if there is an error.
func must[T any](tb testing.TB) func(value T, err error) T {
	tb.Helper()

	return func(value T, err error) T {
		tb.Helper()

		if err != nil {
			tb.Fatal(err)
		}

		return value
	}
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

func TestGetList_KeepsThePage(t *testing.T) {
	t.Parallel()

	query := url.Values{dateFromName: {date}, limitName: {"100"}}
	page := must[ocpi230http.PageRequest](t)(
		ocpi230http.ParsePageRequest(query),
	)
	sent := must[sessions.GetList](t)(sessions.NewGetList(page))
	address := must[types.URL](t)(types.NewURL(endpoint))

	want := endpoint + "?date_from=2019-01-28T12%3A00%3A00Z&limit=100"
	if text := must[string](t)(sent.URL(address)); text != want {
		t.Errorf("got the URL %s, want %s", text, want)
	}

	if !reflect.DeepEqual(sent.Page(), page) {
		t.Errorf("got the page %v, want %v", sent.Page(), page)
	}

	for _, path := range []string{"", slash} {
		got, err := sessions.ParseSender(http.MethodGet, path, query, nil)
		if err != nil || !reflect.DeepEqual(got, sent) {
			t.Errorf("%q: got %v, %v, want %v", path, got, err, sent)
		}
	}
}

func TestGetList_NeedsDateFrom(t *testing.T) {
	t.Parallel()

	var page ocpi230http.PageRequest

	_, err := sessions.NewGetList(page)
	checkFaults(t, err, types.ErrEmptyValue, dateFromName)

	_, err = sessions.GetList{}.URL(must[types.URL](t)(types.NewURL(endpoint)))
	checkFaults(t, err, types.ErrEmptyValue, dateFromName)

	_, err = sessions.GetList{}.URL(types.URL{})
	checkFaults(t, err, types.ErrEmptyValue, dateFromName, "endpoint")

	_, err = sessions.ParseSender(
		http.MethodGet, "", url.Values{dateFromName: {}}, nil,
	)
	checkFaults(t, err, types.ErrEmptyValue, dateFromName)

	for text, fields := range map[string][]string{
		"":                  {dateFromName},
		"date_from=&limit=": {dateFromName, limitName},
	} {
		query := must[url.Values](t)(url.ParseQuery(text))

		got, err := sessions.ParseSender(http.MethodGet, "", query, nil)
		if got != nil {
			t.Errorf("%q: got %v, want nil", text, got)
		}

		checkFaults(t, err, types.ErrEmptyValue, fields...)
	}
}

func TestParseSender_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path string
		want         error
	}{
		{http.MethodPost, "", ocpi230messages.ErrMethodNotAllowed},
		{http.MethodPut, slash, ocpi230messages.ErrMethodNotAllowed},
		{http.MethodGet, "/1234", ocpi230messages.ErrUnknownRequest},
		{http.MethodPut, "/1234/other", ocpi230messages.ErrUnknownRequest},
	} {
		got, err := sessions.ParseSender(test.method, test.path, nil, nil)
		if got != nil || !errors.Is(err, test.want) {
			t.Errorf(
				"%s %q: got %v, %v, want %v",
				test.method, test.path, got, err, test.want,
			)
		}
	}
}

func FuzzParseSender(f *testing.F) {
	f.Add(http.MethodGet, "", "date_from="+date)
	f.Add(http.MethodGet, slash, "limit=1&limit=2")
	address := must[types.URL](f)(types.NewURL(endpoint))

	f.Fuzz(func(t *testing.T, method, path, rawQuery string) {
		query, err := url.ParseQuery(rawQuery)
		if err != nil {
			return
		}

		got, err := sessions.ParseSender(method, path, query, nil)
		if err == nil {
			checkRoundTrip(t, got, address)
		} else {
			checkRefused(t, got, err)
		}
	})
}

// checkRefused checks that there is no request, and that err is an error that
// ParseSender lists.
func checkRefused(t *testing.T, got sessions.Request, err error) {
	t.Helper()

	if got != nil || !slices.ContainsFunc([]error{
		ocpi230messages.ErrUnknownRequest, ocpi230messages.ErrMethodNotAllowed,
		types.ErrEmptyValue, types.ErrInvalidValue,
	}, func(kind error) bool { return errors.Is(err, kind) }) {
		t.Errorf("got %v with the error %v", got, err)
	}
}

// checkRoundTrip builds the URL of a request that was read, and reads it again.
func checkRoundTrip(t *testing.T, want sessions.Request, address types.URL) {
	t.Helper()

	text := must[string](t)(want.URL(address))
	parsed := must[*url.URL](t)(url.Parse(text))
	path := strings.TrimPrefix(parsed.EscapedPath(), "/ocpi/2.3.0/sessions")

	got, err := sessions.ParseSender(want.Method(), path, parsed.Query(), nil)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}
