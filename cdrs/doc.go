// Package cdrs has the requests of the CDRs module of OCPI 2.3.0 Edition 2:
// their method, URL, parameters and body.
//
// # Sending
//
// Create a request, for example with [NewPostCDR]. Its URL method takes the
// endpoint URL, from the version details of the other platform. Its Body method
// returns the JSON to send, or nil.
//
// The answer to a [PostCDR] has the header Location, with the URL of the new
// CDR. [NewGetCDR] takes that URL and uses it as it is.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface, and [ParseReceiver]
// the one that creates a CDR on the Receiver Interface. The eMSP defines the
// URL of each CDR, so it reads a GET for one itself.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// A body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault is a *types.ValidationError, and all faults come back at once.
package cdrs
