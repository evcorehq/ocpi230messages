//go:build !functional && !integration

package ocpi230messages_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpi230messages"
	types "github.com/evcorehq/ocpi230types"
)

// A field that is null does not change, so Field returns nothing for it.
func ExampleNewPatch() {
	patch, err := ocpi230messages.NewPatch[types.Connector]([]byte(`{
		"max_amperage": 16, "tariff_ids": null,
		"last_updated": "2026-12-30T08:00:00Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(patch.LastUpdated())
	fmt.Printf("max_amperage: %s\n", patch.Field("max_amperage"))
	fmt.Println("null:", patch.Nulls())

	_, err = ocpi230messages.NewPatch[types.Connector](
		[]byte(`{"max_amperage": 16}`),
	)
	fmt.Println(errors.Is(err, types.ErrEmptyValue))
	// Output:
	// 2026-12-30T08:00:00Z
	// max_amperage: 16
	// null: [tariff_ids]
	// true
}
