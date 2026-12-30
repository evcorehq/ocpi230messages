# receiver

```go
import "github.com/evcorehq/ocpi230messages/internal/receiver"
```

Only this module can import this package.

Package receiver holds the code that the Receiver Interfaces of the functional
modules share. Their URLs name the owner of the object, and their bodies hold
the object, or a part of it in a PATCH.

## Reference

| Name | What it is |
| --- | --- |
| [`MatchField`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver#MatchField) | MatchField returns an error if the field has a value that is not the same as inURL. |
| [`Fields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver#Fields) | Fields is the body of a PATCH request, as ocpi230messages.Patch gives it. |
| [`Owner`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver#Owner) | Owner is the party that owns a Client Owned Object. |
| [`ReadOwner`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver#ReadOwner) | ReadOwner returns the owner in the first segments of a path, which are at least OwnerSegments. |
| [`RawFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver#RawFields) | RawFields holds the fields of a body that ocpi230messages.NewPatch refuses. |
| [`RefusedFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver#RefusedFields) | RefusedFields returns the fields of a body that ocpi230messages.NewPatch refused only for its last_updated, so that the other faults come back too. |
| [`OwnerSegments`](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver#OwnerSegments) | OwnerSegments is the number of segments that name the owner in a URL. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230messages/internal/receiver).
This package is part of [`ocpi230messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
