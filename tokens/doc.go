// Package tokens has the requests of the Tokens module of OCPI 2.3.0 Edition 2:
// their method, URL, parameters and body.
//
// # Sending
//
// Create a request, for example with [NewPostAuthorize]. Its URL method joins
// the endpoint URL, from the version details of the other platform, with the
// identifiers. Its Body method returns the JSON to send, or nil.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// one to the Receiver Interface. They return one of the types of this package,
// so use a type switch. ParseReceiver also checks that the Token in the body is
// the one that the URL names.
//
// # PATCH
//
// The Patch method of a [PatchToken] returns the fields that change.
// patch.Patch().Apply(stored) returns a copy of the stored Token with them.
//
// # The type of a Token
//
// The parameter type is optional: "Default if omitted: RFID". The Type method
// of a request returns RFID if the URL does not have it. The spec does not list
// every type, so a value that it does not name is valid.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed. A
// body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault is a *types.ValidationError, and all faults come back at once. Only a
// PUT is compared with its URL after its body is valid, so not together with the
// faults of that body.
package tokens
