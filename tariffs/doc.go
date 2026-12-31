// Package tariffs has the requests of the Tariffs module of OCPI 2.3.0
// Edition 2: their method, URL, parameters and body.
//
// # Sending
//
// Create a request, for example with [NewGetTariff]. Its URL method joins the
// endpoint URL, from the version details of the other platform, with the
// identifiers. Its Body method returns the JSON to send, or nil.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// one to the Receiver Interface. ParseReceiver returns one of the types of this
// package, so use a type switch.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// Every other fault is a *types.ValidationError, and all faults come back at
// once.
package tariffs
