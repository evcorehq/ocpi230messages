# hubclientinfo

```go
import "github.com/evcorehq/ocpi230messages/hubclientinfo"
```

Package hubclientinfo has the requests of the Hub Client Info module of OCPI
2.3.0 Edition 2: their method, URL, parameters and body.

A Hub tells each connected party the status of the connection of the others. The
Hub owns the objects.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#hdr-Receiving)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#hdr-Errors)

## Example

An eMSP asks a Hub for all its ClientInfo objects, 100 at a time.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocpi230http"
    "github.com/evcorehq/ocpi230messages/hubclientinfo"

    types "github.com/evcorehq/ocpi230types"
)

const (
    noOffset = 0
    pageSize = 100
)

func main() {
    endpoint, _ := types.NewURL(
        "https://www.server.com/ocpi/2.3.0/hubclientinfo",
    )
    limit := pageSize

    page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
        DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
    })
    request := hubclientinfo.NewGetList(page)

    address, err := request.URL(endpoint)
    fmt.Println(request.Method(), address, err)
}
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/hubclientinfo?limit=100 <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#GetList) | GetList is the request for a page of the ClientInfo objects of a Hub, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#Request) | Request is a request of the Hub Client Info module. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
