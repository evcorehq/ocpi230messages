# sessions

```go
import "github.com/evcorehq/ocpi230messages/sessions"
```

Package sessions has the requests of the Sessions module of OCPI 2.3.0 Edition
2: their method, URL, parameters and body.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#hdr-Receiving)
- [PATCH](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#hdr-PATCH)
- [The list needs date_from](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#hdr-The_list_needs_date_from)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#hdr-Errors)

## Example

An eMSP asks a CPO for the Sessions that changed since a date.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocpi230http"
    "github.com/evcorehq/ocpi230messages/sessions"

    types "github.com/evcorehq/ocpi230types"
)

// noOffset asks for the first page.
const noOffset = 0

func main() {
    dateFrom, _ := types.NewDateTime("2019-01-28T12:00:00Z")
    endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/sessions")

    page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
        DateFrom: &dateFrom, DateTo: nil, Offset: noOffset, Limit: nil,
    })

    request, err := sessions.NewGetList(page)
    if err != nil {
        fmt.Println(err)

        return
    }

    address, err := request.URL(endpoint)
    fmt.Println(request.Method(), address, err)
}
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/sessions?date_from=2019-01-28T12%3A00%3A00Z <nil>
```

## GetSessionFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code: "Country code of the CPO performing the GET on the eMSP's system." |
| `PartyId` | `types.CiString3` | PartyId is party_id: "Party ID (Provider ID) of the CPO performing the GET on the eMSP's system." |
| `SessionId` | `types.CiString36` | SessionId is session_id: "id of the Session object to get from the eMSP's system." |

## PatchSessionFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code: the country code of the CPO. |
| `PartyId` | `types.CiString3` | PartyId is party_id: the party ID of the CPO. |
| `SessionId` | `types.CiString36` | SessionId is session_id: the id of the Session to change. |
| `Patch` | `ocpi230messages.Patch[types.Session]` | Patch holds the fields of the Session that change. |

## PutChargingPreferencesFields

| Field | Type | What it holds |
| --- | --- | --- |
| `SessionId` | `types.CiString36` | SessionId is session_id: "Session.id of the Session for which the Charging Preferences are to be set." |
| `ChargingPreferences` | `types.ChargingPreferences` | ChargingPreferences is the "Updated Charging Preferences of the driver for this Session." |

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#GetList) | GetList is the request for a page of the Sessions of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#NewGetList) | NewGetList creates a GetList. |
| [`GetSession`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#GetSession) | GetSession is the request of a CPO for "the current version of a Session object from the eMSP's system", on the Receiver Interface. |
| [`NewGetSession`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#NewGetSession) | NewGetSession creates a GetSession. |
| [`GetSessionFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#GetSessionFields) | GetSessionFields holds the fields of a GetSession. |
| [`PatchSession`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#PatchSession) | PatchSession is the request of a CPO to change fields of a Session, on the Receiver Interface. |
| [`NewPatchSession`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#NewPatchSession) | NewPatchSession creates a PatchSession. |
| [`PatchSessionFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#PatchSessionFields) | PatchSessionFields holds the fields of a PatchSession. |
| [`PutChargingPreferences`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#PutChargingPreferences) | PutChargingPreferences is the request of an eMSP to "Set/update the driver's Charging Preferences for this charging session", on the Sender Interface. |
| [`NewPutChargingPreferences`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#NewPutChargingPreferences) | NewPutChargingPreferences creates a PutChargingPreferences. |
| [`PutChargingPreferencesFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#PutChargingPreferencesFields) | PutChargingPreferencesFields holds the fields of a PutChargingPreferences. |
| [`PutSession`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#PutSession) | PutSession is the request of a CPO to store a new Session or to replace one, on the Receiver Interface. |
| [`NewPutSession`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#NewPutSession) | NewPutSession creates a PutSession. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#Request) | Request is a request of the Sessions module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetSession, a PutSession or a PatchSession. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions#ParseSender) | ParseSender reads a request to the Sender Interface: a GetList or a PutChargingPreferences. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/sessions).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
