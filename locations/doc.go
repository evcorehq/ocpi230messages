// Package locations has the requests of the Locations module of OCPI 2.3.0
// Edition 2: their method, URL and parameters.
//
// The package is in development. It has the GET requests now. PUT and PATCH
// come next.
//
// # Sending
//
// Create a request, for example with [NewGetObject]. Its URL method joins the
// endpoint URL, from the version details of the other platform, with the
// identifiers.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// one to the Receiver Interface. They return one of the types of this package,
// so use a type switch. There is a function for each interface, because the
// same path means a different thing on each.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// Every other fault is a *types.ValidationError, and all faults come back at
// once.
package locations
