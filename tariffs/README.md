# tariffs

```go
import "github.com/evcorehq/ocpi230messages/tariffs"
```

Package tariffs has the requests of the Tariffs module of OCPI 2.3.0 Edition 2:
their method, URL, parameters and body.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#hdr-Receiving)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#hdr-Errors)

## Example

An eMSP asks a CPO for all its Tariffs, 100 at a time.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocpi230http"
    "github.com/evcorehq/ocpi230messages/tariffs"

    types "github.com/evcorehq/ocpi230types"
)

const (
    noOffset = 0
    pageSize = 100
)

func main() {
    endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tariffs")
    limit := pageSize

    page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
        DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
    })
    request := tariffs.NewGetList(page)

    address, err := request.URL(endpoint)
    fmt.Println(request.Method(), address, err)
}
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/tariffs?limit=100 <nil>
```

## GetTariffFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the CPO performing the GET request on the eMSP's system." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the CPO performing the GET request on the eMSP's system." |
| `TariffId` | `types.CiString36` | TariffId is tariff_id, required: "Tariff.id of the Tariff object to retrieve." |

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#GetList) | GetList is the request for a page of the Tariffs of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`GetTariff`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#GetTariff) | GetTariff is the request of a CPO for one of its Tariffs in the eMSP's system, on the Receiver Interface. |
| [`NewGetTariff`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#NewGetTariff) | NewGetTariff creates a GetTariff. |
| [`GetTariffFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#GetTariffFields) | GetTariffFields holds the fields of a GetTariff. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#Request) | Request is a request of the Tariffs module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetTariff. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
