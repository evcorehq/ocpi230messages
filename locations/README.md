# locations

```go
import "github.com/evcorehq/ocpi230messages/locations"
```

Package locations has the requests of the Locations module of OCPI 2.3.0 Edition
2: their method, URL and parameters.

The package is in development. It has the Sender Interface now. The Receiver
Interface comes next.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#hdr-Receiving)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#hdr-Errors)

## Example

An eMSP asks a CPO for one Location.

```go
locationId, _ := types.NewCiString36("LOC1")
endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/locations")

request, err := locations.NewGetObject(locations.GetObjectFields{
    LocationId: locationId, EvseUid: nil, ConnectorId: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

address, err := request.URL(endpoint)
fmt.Println(request.Method(), address, err)
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/locations/LOC1 <nil>
```

## GetObjectFields

| Field | Type | What it holds |
| --- | --- | --- |
| `LocationId` | `types.CiString36` | LocationId is location_id, required: "Location.id of the Location object to retrieve." |
| `EvseUid` | `*types.CiString36` | EvseUid is evse_uid: "Evse.uid, required when requesting an EVSE or Connector object." |
| `ConnectorId` | `*types.CiString36` | ConnectorId is connector_id: "Connector.id, required when requesting a Connector object." |

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#GetList) | GetList is the request for a page of the Locations of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#NewGetList) | NewGetList creates a GetList. |
| [`GetObject`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#GetObject) | GetObject is the request for one Location, EVSE or Connector of a CPO, on the Sender Interface. |
| [`NewGetObject`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#NewGetObject) | NewGetObject creates a GetObject. |
| [`GetObjectFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#GetObjectFields) | GetObjectFields holds the fields of a GetObject. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#Request) | Request is a request of the Locations module. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations#ParseSender) | ParseSender reads a request to the Sender Interface: a GetList or a GetObject. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/locations).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
