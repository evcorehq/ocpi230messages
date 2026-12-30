package sessions

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/internal/request"
)

// The path of a list has no segments.
const noSegments = 0

// ParseSender reads a request to the Sender Interface: a [GetList].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. The query is that of the
// URL.
//
// It returns an error that wraps:
//   - [ocpi230messages.ErrUnknownRequest] if the path is not empty.
//   - [ocpi230messages.ErrMethodNotAllowed] if the method is not GET.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Sessions, Sender Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ParseSender(method, path string, query url.Values) (Request, error) {
	if len(request.Segments(path)) != noSegments {
		return nil, ocpi230messages.ErrUnknownRequest
	}

	return readGetList(method, query)
}

// readGetList reads a request for the list.
//
//nolint:ireturn // ParseSender returns the interface.
func readGetList(method string, query url.Values) (Request, error) {
	if method != http.MethodGet {
		return nil, ocpi230messages.ErrMethodNotAllowed
	}

	page, err := ocpi230http.ParsePageRequest(query)
	if !query.Has(dateFromName) {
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
