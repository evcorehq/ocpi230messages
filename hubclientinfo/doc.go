// Package hubclientinfo has the requests of the Hub Client Info module of OCPI
// 2.3.0 Edition 2: their method, URL, parameters and body.
//
// A Hub tells each connected party the status of the connection of the others.
// The Hub owns the objects.
//
// # Sending
//
// Create a request, for example with [NewPutClientInfo]. Its URL method joins
// the endpoint URL, from the version details of the other platform, with the
// identifiers. Its Body method returns the JSON to send, or nil.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// one to the Receiver Interface. ParseReceiver returns one of the types of this
// package, so use a type switch. It also checks that the ClientInfo in the body
// is the one that the URL names.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// A body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault is a *types.ValidationError, and all faults come back at once. A PUT
// compares its URL with the object only when the body is valid.
package hubclientinfo
