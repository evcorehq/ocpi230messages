// Package ocpi230messages is the root of the requests of OCPI 2.3.0 Edition 2:
// their method, URL, parameters and body, and PATCH.
//
// The module is in development. The plan in docs/plans/messages-library.md
// lists the work. Each functional module of OCPI gets its own package. This one
// has the errors that they share.
//
// # Errors
//
// A path or a method that an interface does not define gives
// [ErrUnknownRequest] or [ErrMethodNotAllowed]. Every other fault is a
// *types.ValidationError of ocpi230types, which names the parameter.
package ocpi230messages
