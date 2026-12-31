# request

```go
import "github.com/evcorehq/ocpi230messages/internal/request"
```

Only this module can import this package.

Package request holds the code that the packages of the functional modules
share: it builds and reads the URL of a request, compares the URL with the body,
and reads a text field of a body.

## Reference

| Name | What it is |
| --- | --- |
| [`CloneUnknown`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#CloneUnknown) | CloneUnknown returns a copy of the fields that shares no bytes with them. |
| [`Match`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Match) | Match returns a \*types.ValidationError that wraps types.ErrInvalidValue if inBody is not the same as inURL, ignoring case. |
| [`Read`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Read) | Read returns the value of a segment of a path, created with create. |
| [`ReadQuery`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#ReadQuery) | ReadQuery returns the value of an optional parameter of a query, created with create, or the zero value if the query does not have it. |
| [`ReadText`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#ReadText) | ReadText returns the value of a field that is a JSON string, created with create. |
| [`Require`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Require) | Require returns an error that joins one \*types.ValidationError for each parameter without a value, which wraps types.ErrEmptyValue. |
| [`Segments`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Segments) | Segments returns the segments of path, the escaped part of a URL after the endpoint URL. |
| [`URL`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#URL) | URL returns the URL of a request: the endpoint URL, then each segment, then the query. |
| [`Field`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Field) | Field is a field of a JSON object, as the tables of the spec list it. |
| [`Parameter`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Parameter) | Parameter is a parameter of a request, as the tables of the spec list it. |
| [`Text`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Text) | Text is a type of ocpi230types that holds text and ignores case, such as types.CiString36. |
| [`Null`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Null) | Null is the JSON value null. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request).
This package is part of [`ocpi230messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
