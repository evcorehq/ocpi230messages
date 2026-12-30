package ocpi230messages

import "errors"

var (
	// ErrUnknownRequest is the error for a path that the interface of the
	// module does not define, such as a path with too many segments. Use
	// [errors.Is] to check for it.
	ErrUnknownRequest = errors.New("the interface does not define this path")

	// ErrMethodNotAllowed is the error for a method that the interface of the
	// module does not define for the path: the spec marks it "n/a". Use
	// [errors.Is] to check for it.
	ErrMethodNotAllowed = errors.New(
		"the interface does not define this method for the path",
	)
)
