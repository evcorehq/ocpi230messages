package locations

import (
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/internal/request"
)

// ParseSender reads a request to the Sender Interface: a [GetList] or a
// [GetObject].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. The query is that of the
// URL.
//
// It returns an error that wraps:
//   - [ocpi230messages.ErrUnknownRequest] if the path has more than three
//     segments.
//   - [ocpi230messages.ErrMethodNotAllowed] if the method is not GET.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Sender Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ParseSender(method, path string, query url.Values) (Request, error) {
	segments := request.Segments(path)

	if len(segments) > connectorSegments {
		return nil, ocpi230messages.ErrUnknownRequest
	}

	if method != http.MethodGet {
		return nil, ocpi230messages.ErrMethodNotAllowed
	}

	if len(segments) == noSegments {
		page, err := ocpi230http.ParsePageRequest(query)

		return resultOf(NewGetList(page), err)
	}

	object, err := readObjectPath(getObjectSection, segments)

	return resultOf(GetObject{get: get{}, path: object}, err)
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
