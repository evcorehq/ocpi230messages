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

## Reference

| Name | What it is |
| --- | --- |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#GetList) | GetList is the request for a page of the InvoiceReconciliationRecords of a party, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation#Request) | Request is a request of the Invoice Reconciliation module. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/invoicereconciliation).
This package is part of [`ocpi230messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
