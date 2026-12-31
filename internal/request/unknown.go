package request

import (
	"slices"

	"github.com/evcorehq/ocpi230http"
)

// CloneUnknown returns a copy of the fields that shares no bytes with them. It
// returns nil for nil.
func CloneUnknown(
	fields []ocpi230http.UnknownField,
) []ocpi230http.UnknownField {
	cloned := slices.Clone(fields)
	for index := range cloned {
		cloned[index].Value = slices.Clone(cloned[index].Value)
	}

	return cloned
}
