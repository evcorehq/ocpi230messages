# tokens

```go
import "github.com/evcorehq/ocpi230messages/tokens"
```

Package tokens has the requests of the Tokens module of OCPI 2.3.0 Edition 2:
their method, URL, parameters and body.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#hdr-Receiving)
- [PATCH](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#hdr-PATCH)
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

## GetTokenFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the eMSP requesting this GET from the CPO system." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the eMSP requesting this GET from the CPO system." |
| `TokenUid` | `types.CiString36` | TokenUid is token_uid, required: "Token.uid of the Token object to retrieve." |
| `Type` | `types.TokenType` | Type is type: "Token.type of the Token to retrieve." If it is empty, the URL does not have it, and it means RFID. |

## PatchTokenFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: the country code of the eMSP. |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: the party ID of the eMSP. |
| `TokenUid` | `types.CiString36` | TokenUid is token_uid, required: the uid of the Token to change. |
| `Type` | `types.TokenType` | Type is type: the type of the Token to change. If it is empty, the URL does not have it, and it means RFID. |
| `Patch` | `ocpi230messages.Patch[types.Token]` | Patch holds the fields of the Token that change. It is required. |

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
| [`GetToken`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#GetToken) | GetToken is the request of an eMSP for one of its Tokens in the CPO system, on the Receiver Interface. |
| [`NewGetToken`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#NewGetToken) | NewGetToken creates a GetToken. |
| [`GetTokenFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#GetTokenFields) | GetTokenFields holds the fields of a GetToken. |
| [`PatchToken`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#PatchToken) | PatchToken is the request of an eMSP to change fields of a Token, on the Receiver Interface. |
| [`NewPatchToken`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#NewPatchToken) | NewPatchToken creates a PatchToken. |
| [`PatchTokenFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#PatchTokenFields) | PatchTokenFields holds the fields of a PatchToken. |
| [`PostAuthorize`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#PostAuthorize) | PostAuthorize is the request of a CPO to "Do a 'real-time' authorization request to the eMSP system", on the Sender Interface. |
| [`NewPostAuthorize`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#NewPostAuthorize) | NewPostAuthorize creates a PostAuthorize. |
| [`PostAuthorizeFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#PostAuthorizeFields) | PostAuthorizeFields holds the fields of a PostAuthorize. |
| [`PutToken`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#PutToken) | PutToken is the request of an eMSP to store a new Token or to replace one, on the Receiver Interface. |
| [`NewPutToken`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#NewPutToken) | NewPutToken creates a PutToken. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#Request) | Request is a request of the Tokens module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetToken, a PutToken or a PatchToken. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens#ParseSender) | ParseSender reads a request to the Sender Interface: a GetList or a PostAuthorize. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/tokens).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
