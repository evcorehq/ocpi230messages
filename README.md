# ocpi230messages

[![CI](https://github.com/evcorehq/ocpi230messages/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi230messages/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi230messages.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi230messages)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi230messages?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi230messages` describes the requests of OCPI 2.3.0 Edition 2 in Go: their
method, URL, parameters and body, and PATCH.

> **Status:** in development, before v1.0.0. The package
> [locations](locations/README.md) builds and reads the requests of the
> Locations module. [sessions](sessions/README.md),
> [tokens](tokens/README.md), [tariffs](tariffs/README.md),
> [cdrs](cdrs/README.md),
> [invoicereconciliation](invoicereconciliation/README.md) and
> [hubclientinfo](hubclientinfo/README.md) do so for their modules. The other
> modules come next.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The library will turn a request into checked Go values, and back. It opens no
connection: use it with any HTTP client or server. The
[plan](docs/plans/messages-library.md) lists its design and its tasks.

| It will | It never does, and where that lives |
| --- | --- |
| Build and read the URL and the parameters of each request | Send or serve HTTP: the program that uses it |
| Check a body against its URL | Define the objects: [ocpi230types](https://github.com/evcorehq/ocpi230types) |
| Read a PATCH and apply it to an object | Read headers, pages, responses or the JSON of an object: [ocpi230http](https://github.com/evcorehq/ocpi230http) |

The spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), at
the tag `v2.3.0-ed2`. [ocpi.md](https://evcorehq.github.io/ocpi.md/ocpi230.html)
has the same text on one page.

## Requirements

- Go 1.26 or later.

## Dependencies

The library uses two modules:

| Module | Reason |
| --- | --- |
| [ocpi230types](https://github.com/evcorehq/ocpi230types) | The objects and the types of the parameters. Its errors are the errors of this library |
| [ocpi230http](https://github.com/evcorehq/ocpi230http) | The JSON of the objects, and the parameters of a page |

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.

The files in `testdata/spec` are unchanged copies of the OCPI specification,
copyright EVRoaming Foundation, under
[their own license](testdata/spec/SOURCE.md).
