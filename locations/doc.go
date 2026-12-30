// Package locations has the requests of the Locations module of OCPI 2.3.0
// Edition 2: their method, URL and parameters.
//
// The package is in development. It builds the requests of the Sender
// Interface. Reading them, and the Receiver Interface, come next.
//
// # Sending
//
// Create a request, for example with [NewGetObject]. Its URL method joins the
// endpoint URL, from the version details of the other platform, with the
// identifiers.
//
// # Errors
//
// Every fault is a *types.ValidationError, and all faults come back at once.
package locations
