// Package locations has the requests of the Locations module of OCPI 2.3.0
// Edition 2: their method, URL, parameters and body.
//
// The package is in development. It builds the GET and PUT requests, and reads
// the GET requests. Reading PUT, and PATCH, come next.
//
// # Sending
//
// Create a request, for example with [NewPutEVSE]. Its URL method joins the
// endpoint URL, from the version details of the other platform, with the
// identifiers. Its Body method returns the JSON to send, or nil.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// one to the Receiver Interface. They return one of the types of this package,
// so use a type switch. There is a function for each interface, because the
// same path means a different thing on each.
//
// # Parents
//
// When a PUT holds an EVSE or a Connector, "the Receiver SHALL also set the new
// last_updated value on the parent" objects. This package does not do that,
// because it needs the stored Location.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// Every other fault is a *types.ValidationError, and all faults come back at
// once.
package locations
