# request

```go
import "github.com/evcorehq/ocpi230messages/internal/request"
```

Only this module can import this package.

Package request holds the code that the packages of the functional modules
share: it builds and reads the URL of a request.

## Reference

| Name | What it is |
| --- | --- |
| [`Read`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Read) | Read returns the value of a segment of a path, created with create. |
| [`Require`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Require) | Require returns an error that joins one \*types.ValidationError for each parameter without a value, which wraps types.ErrEmptyValue. |
| [`Segments`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Segments) | Segments returns the segments of path, the escaped part of a URL after the endpoint URL. |
| [`URL`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#URL) | URL returns the URL of a request: the endpoint URL, then each segment, then the query. |
| [`Parameter`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request#Parameter) | Parameter is a parameter of a request, as the tables of the spec list it. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/request).
This package is part of [`ocpi230messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
