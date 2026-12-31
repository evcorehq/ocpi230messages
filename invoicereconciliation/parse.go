package invoicereconciliation

import (
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230messages"
	"github.com/evcorehq/ocpi230messages/internal/request"
)

// noSegments is the number of segments of the path of a list.
const noSegments = 0

// ParseSender reads a request to the Sender Interface, which is always a
// [GetList].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath. For the list it is empty or "/". The query is that of
// the URL.
//
// It returns an error that wraps:
//   - [ocpi230messages.ErrUnknownRequest] if the path is not that of the list.
//   - [ocpi230messages.ErrMethodNotAllowed] if the method is not GET.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation, Sender Interface.
func ParseSender(method, path string, query url.Values) (GetList, error) {
	if len(request.Segments(path)) != noSegments {
		return GetList{}, ocpi230messages.ErrUnknownRequest
	}

	if method != http.MethodGet {
		return GetList{}, ocpi230messages.ErrMethodNotAllowed
	}

	page, err := ocpi230http.ParsePageRequest(query)
	if err != nil {
		return GetList{}, err
	}

	return NewGetList(page), nil
}
