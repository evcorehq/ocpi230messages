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

A Hub asks an eMSP for the ClientInfo of a CPO, to check it.

```go
endpoint, _ := types.NewURL(
    "https://www.server.com/ocpi/2.3.0/hubclientinfo",
)
countryCode, _ := types.NewCiString2("NL")
partyId, _ := types.NewCiString3("ALL")

request, err := hubclientinfo.NewGetClientInfo(
    hubclientinfo.GetClientInfoFields{
        CountryCode: countryCode, PartyId: partyId,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

address, err := request.URL(endpoint)
fmt.Println(request.Method(), address, err)
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/hubclientinfo/NL/ALL <nil>
```

## GetClientInfoFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the requested ClientInfo object." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the requested ClientInfo object." |

## Reference

| Name | What it is |
| --- | --- |
| [`GetClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#GetClientInfo) | GetClientInfo is the request of a Hub for a ClientInfo object in the system of a connected party, on the Receiver Interface. |
| [`NewGetClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#NewGetClientInfo) | NewGetClientInfo creates a GetClientInfo. |
| [`GetClientInfoFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#GetClientInfoFields) | GetClientInfoFields holds the fields of a GetClientInfo. |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#GetList) | GetList is the request for a page of the ClientInfo objects of a Hub, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`PutClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#PutClientInfo) | PutClientInfo is the request of a Hub to push a new or updated ClientInfo object to a connected party, on the Receiver Interface. |
| [`NewPutClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#NewPutClientInfo) | NewPutClientInfo creates a PutClientInfo. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#Request) | Request is a request of the Hub Client Info module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetClientInfo or a PutClientInfo. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/hubclientinfo).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
