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

A CPO asks an eMSP for a CDR that it posted before. The URL is the one that the
eMSP gave in the header Location of its answer.

```go
endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs")
location, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs/1234")

request, err := cdrs.NewGetCDR(location)
if err != nil {
    fmt.Println(err)

    return
}

address, err := request.URL(endpoint)
fmt.Println(request.Method(), address, err)
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/cdrs/1234 <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`GetCDR`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#GetCDR) | GetCDR is the request of a CPO for a CDR that it posted to an eMSP, on the Receiver Interface. |
| [`NewGetCDR`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/cdrs#NewGetCDR) | NewGetCDR creates a GetCDR for the URL in the header Location. |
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
