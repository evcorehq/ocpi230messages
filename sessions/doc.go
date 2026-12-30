// Package sessions has the requests of the Sessions module of OCPI 2.3.0
// Edition 2: their method, URL, parameters and body.
//
// The package is in development. It has the GET list of the Sender Interface.
//
// # Sending
//
// Create a request with [NewGetList]. Its URL method joins the endpoint URL,
// from the version details of the other platform, with the parameters.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface. It returns one of the
// types of this package, so use a type switch.
//
// # The list needs date_from
//
// The table of the parameters requires date_from, so a [GetList] without it is
// an error, although two example URLs of the spec do not have it.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// Every other fault is a *types.ValidationError, and all faults come back at
// once.
package sessions
