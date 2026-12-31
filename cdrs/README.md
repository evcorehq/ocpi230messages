# cdrs

```go
import "github.com/evcorehq/ocpi230messages/cdrs"
```

Package cdrs has the requests of the CDRs module of OCPI 2.3.0 Edition 2: their
method, URL, parameters and body.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#hdr-Receiving)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#hdr-Errors)

## Example

An eMSP asks a CPO for all its CDRs, 100 at a time.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocpi230http"
    "github.com/evcorehq/ocpi230messages/cdrs"

    types "github.com/evcorehq/ocpi230types"
)

const (
    noOffset = 0
    pageSize = 100
)

func main() {
    endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs")
    limit := pageSize

    page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
        DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
    })
    request := cdrs.NewGetList(page)

    address, err := request.URL(endpoint)
    fmt.Println(request.Method(), address, err)
}
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/cdrs?limit=100 <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#GetList) | GetList is the request for a page of the CDRs of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`PostCDR`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#PostCDR) | PostCDR is the request of a CPO that "Creates a new CDR" in the eMSP's system, on the Receiver Interface. |
| [`NewPostCDR`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#NewPostCDR) | NewPostCDR creates a PostCDR. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface that creates a CDR: a PostCDR. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#Request) | Request is a request of the CDRs module. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
