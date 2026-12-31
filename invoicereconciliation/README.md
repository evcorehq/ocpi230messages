# invoicereconciliation

```go
import "github.com/evcorehq/ocpi230messages/invoicereconciliation"
```

Package invoicereconciliation has the requests of the Invoice Reconciliation
module of OCPI 2.3.0 Edition 2: their method, URL, parameters and body.

The CPO owns the records, or the eMSP if it sends the invoices: the spec calls
that reverse billing.

The package reference also explains:

- [Sending](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#hdr-Sending)
- [Receiving](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#hdr-Receiving)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#hdr-Errors)

## Example

An eMSP asks a CPO for all its records, 100 at a time.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocpi230http"
    "github.com/evcorehq/ocpi230messages/invoicereconciliation"

    types "github.com/evcorehq/ocpi230types"
)

const (
    noOffset = 0
    pageSize = 100
)

func main() {
    endpoint, _ := types.NewURL(
        "https://www.server.com/ocpi/2.3.0/invoicereconciliation",
    )
    limit := pageSize

    page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
        DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
    })
    request := invoicereconciliation.NewGetList(page)

    address, err := request.URL(endpoint)
    fmt.Println(request.Method(), address, err)
}
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/invoicereconciliation?limit=100 <nil>
```

## GetRecordFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the CPO requesting data from the eMSP system." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the CPO requesting data from the eMSP system." |
| `Id` | `types.CiString36` | Id is id, required: "Identifier of the InvoiceReconciliationRecord object to retrieve." |

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#GetList) | GetList is the request for a page of the InvoiceReconciliationRecords of a party, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`GetRecord`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#GetRecord) | GetRecord is the request of a party for one of its InvoiceReconciliationRecords in the system of the other party, on the Receiver Interface. |
| [`NewGetRecord`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#NewGetRecord) | NewGetRecord creates a GetRecord. |
| [`GetRecordFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#GetRecordFields) | GetRecordFields holds the fields of a GetRecord. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#Request) | Request is a request of the Invoice Reconciliation module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetRecord. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
