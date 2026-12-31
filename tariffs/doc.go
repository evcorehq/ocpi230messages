// Package tariffs has the requests of the Tariffs module of OCPI 2.3.0
// Edition 2: their method, URL, parameters and body.
//
// # Sending
//
// Create a request, for example with [NewPutTariff]. Its URL method joins the
// endpoint URL, from the version details of the other platform, with the
// identifiers. Its Body method returns the JSON to send, or nil.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// one to the Receiver Interface. ParseReceiver returns one of the types of this
// package, so use a type switch. It also checks that the Tariff in the body is
// the one that the URL names.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// A body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault is a *types.ValidationError, and all faults come back at once. Only the
// comparison of the body with the URL waits until the body is valid.
package tariffs
