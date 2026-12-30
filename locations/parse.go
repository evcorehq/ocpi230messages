package locations

import (
	"encoding/json"
	"errors"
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

// ParseReceiver reads a request to the Receiver Interface: a
// [GetClientOwnedObject].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. A GET request has no
// body, so its body is ignored.
//
// It returns an error that wraps:
//   - [ocpi230messages.ErrUnknownRequest] if the path does not have three, four
//     or five segments.
//   - [ocpi230messages.ErrMethodNotAllowed] if the method is not GET. PUT and
//     PATCH come next.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ParseReceiver(
	method, path string, _ json.RawMessage,
) (Request, error) {
	segments := request.Segments(path)
	objectSegments := len(segments) - ownerSegments

	if objectSegments < locationSegments ||
		objectSegments > connectorSegments {
		return nil, ocpi230messages.ErrUnknownRequest
	}

	if method != http.MethodGet {
		return nil, ocpi230messages.ErrMethodNotAllowed
	}

	party, ownerErr := readOwner(getOwnedSection, segments)
	object, pathErr := readObjectPath(getOwnedSection, segments[ownerSegments:])

	return resultOf(GetClientOwnedObject{
		GetObject: GetObject{get: get{}, path: object}, owner: party,
	}, errors.Join(ownerErr, pathErr))
}

// resultOf returns found, or nil if there is an error.
//
//nolint:ireturn // ParseSender and ParseReceiver return the interface.
func resultOf(found Request, err error) (Request, error) {
	if err != nil {
		return nil, err
	}

	return found, nil
}
