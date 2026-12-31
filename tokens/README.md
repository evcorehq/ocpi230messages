# tokens

```go
import "github.com/evcorehq/ocpi230messages/tokens"
```

Package tokens has the requests of the Tokens module of OCPI 2.3.0 Edition 2:
their method, URL, parameters and body.

The package is in development. It has the requests of the Sender Interface.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#hdr-Receiving)
- [The type of a Token](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#hdr-The_type_of_a_Token)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#hdr-Errors)

## Example

A CPO asks an eMSP for all its Tokens, 100 at a time.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocpi230http"
    "github.com/evcorehq/ocpi230messages/tokens"

    types "github.com/evcorehq/ocpi230types"
)

const (
    noOffset = 0
    pageSize = 100
)

func main() {
    endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tokens")
    limit := pageSize

    page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
        DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
    })
    request := tokens.NewGetList(page)

    address, err := request.URL(endpoint)
    fmt.Println(request.Method(), address, err)
}
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/tokens?limit=100 <nil>
```

## PostAuthorizeFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TokenUid` | `types.CiString36` | TokenUid is token_uid, required: "Token.uid of the Token for which authorization is requested." |
| `Type` | `types.TokenType` | Type is type: "Token.type of the Token for which this authorization is." If it is empty, the URL does not have it, and it means RFID. |
| `LocationReferences` | `*types.LocationReferences` | LocationReferences is the "Location and EVSEs for which the Token is requested to be authorized", or nil. |

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#GetList) | GetList is the request for a page of the Tokens of an eMSP, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#NewGetList) | NewGetList creates a GetList. |
| [`PostAuthorize`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#PostAuthorize) | PostAuthorize is the request of a CPO to "Do a 'real-time' authorization request to the eMSP system", on the Sender Interface. |
| [`NewPostAuthorize`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#NewPostAuthorize) | NewPostAuthorize creates a PostAuthorize. |
| [`PostAuthorizeFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#PostAuthorizeFields) | PostAuthorizeFields holds the fields of a PostAuthorize. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#Request) | Request is a request of the Tokens module. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#ParseSender) | ParseSender reads a request to the Sender Interface: a GetList or a PostAuthorize. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
