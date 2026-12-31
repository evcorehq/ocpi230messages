package sessions

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/internal/request"
)

const (
	// noSegments is the number of segments of the path of a list.
	noSegments = 0
	// preferencesSegments is the number of segments of the path of the charging
	// preferences: the Session and charging_preferences.
	preferencesSegments = 2
	sessionSegment      = 0
	suffixSegment       = 1
	// noValues is the number of values of a parameter that is missing.
	noValues = 0
)

// ParseSender reads a request to the Sender Interface: a [GetList] or a
// [PutChargingPreferences].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. The query is that of the
// URL. A GET request has no body, so its body is ignored.
//
// It returns an error that wraps:
//   - [ocpi230messages.ErrUnknownRequest] if the path is not empty and is not
//     that of the charging preferences of a Session.
//   - [ocpi230messages.ErrMethodNotAllowed] if the method is not GET for the
//     list, or not PUT for the charging preferences.
//   - [ocpi230http.ErrInvalidJSON] if the body is not valid JSON.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter and field that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Sessions, Sender Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ParseSender(
	method, path string, query url.Values, body json.RawMessage,
) (Request, error) {
	segments := request.Segments(path)

	switch {
	case len(segments) == noSegments:
		return readGetList(method, query)
	case !isPreferences(segments):
		return nil, ocpi230messages.ErrUnknownRequest
	case method != http.MethodPut:
		return nil, ocpi230messages.ErrMethodNotAllowed
	default:
		found, err := readPutChargingPreferences(segments[sessionSegment], body)

		return resultOf(found, err)
	}
}

// isPreferences tells if segments, which are still escaped, are the path of the
// charging preferences.
func isPreferences(segments []string) bool {
	if len(segments) != preferencesSegments {
		return false
	}

	suffix, err := url.PathUnescape(segments[suffixSegment])

	return err == nil && suffix == preferencesSegment
}

// readGetList reads a request for the list.
//
//nolint:ireturn // ParseSender returns the interface.
func readGetList(method string, query url.Values) (Request, error) {
	if method != http.MethodGet {
		return nil, ocpi230messages.ErrMethodNotAllowed
	}

	page, err := ocpi230http.ParsePageRequest(query)
	if len(query[dateFromName]) == noValues {
		err = errors.Join(missingDateFrom(), err)
	}

	return resultOf(GetList{page: page}, err)
}

// resultOf returns found, or nil if there is an error.
//
//nolint:ireturn // ParseSender returns the interface.
func resultOf(found Request, err error) (Request, error) {
	if err != nil {
		return nil, err
	}

	return found, nil
}
