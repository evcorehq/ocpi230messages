// Package invoicereconciliation has the requests of the Invoice Reconciliation
// module of OCPI 2.3.0 Edition 2: their method, URL, parameters and body.
//
// The CPO owns the records, or the eMSP if it sends the invoices: the spec
// calls that reverse billing.
//
// # Sending
//
// Create a request with [NewGetList]. Its URL method takes the endpoint URL,
// from the version details of the other platform, and adds the parameters.
//
// # Receiving
//
// [ParseSender] reads a request to the Sender Interface.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230messages.ErrUnknownRequest or ocpi230messages.ErrMethodNotAllowed.
// Every other fault is a *types.ValidationError, and all faults come back at
// once.
package invoicereconciliation
