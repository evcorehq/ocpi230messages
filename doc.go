// Package ocpi230messages is the root of the requests of OCPI 2.3.0 Edition 2:
// their method, URL, parameters and body, and PATCH.
//
// The module is in development. The plan in docs/plans/messages-library.md
// lists the work. Each functional module of OCPI gets its own package. This one
// has what they share: the errors and the [Patch].
//
// # PATCH
//
// A [Patch] holds the fields of an object that change. [NewPatch] reads it, and
// [Patch.Apply] puts it on the stored object and checks the result as a whole.
//
// # Errors
//
// A path or a method that an interface does not define gives
// [ErrUnknownRequest] or [ErrMethodNotAllowed]. A body that is not valid JSON
// gives ocpi230http.ErrInvalidJSON. Every other fault is a
// *types.ValidationError of ocpi230types, which names the parameter or the
// field.
package ocpi230messages
