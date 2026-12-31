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

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#GetList) | GetList is the request for a page of the Tariffs of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs#Request) | Request is a request of the Tariffs module. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tariffs).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
