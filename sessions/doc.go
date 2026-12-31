// Package sessions has the requests of the Sessions module of OCPI 2.3.0
// Edition 2: their method, URL, parameters and body.
//
// # Sending
//
// Create a request, for example with [NewPutChargingPreferences]. Its URL
// method joins the endpoint URL, from the version details of the other
// platform, with the identifiers. Its Body method returns the JSON to send, or
// nil.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// one to the Receiver Interface. They return one of the types of this package,
// so use a type switch. ParseReceiver also checks that the Session in the body
// is the one that the URL names.
//
// # PATCH
//
// The Patch method of a [PatchSession] returns the fields that change, and its
// Apply method puts them on the stored Session. The charging_periods are added
// to the existing ones.
//
// # The list needs date_from
//
// The table of the parameters requires date_from, so a [GetList] without it is
// an error, although two example URLs of the spec do not have it.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed. A
// body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault is a *types.ValidationError, and all faults come back at once. Only a
// PUT is compared with its URL after its body is valid, so not together with the
// faults of that body.
package sessions
