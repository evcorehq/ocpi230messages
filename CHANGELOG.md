# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- `sessions`: the requests of the Sender Interface, GET list and PUT charging
  preferences, and `ParseSender`, which reads them. A list needs `date_from`.
- `sessions`: the requests of the Receiver Interface, GET, PUT and PATCH, and
  `ParseReceiver`, which reads them and checks the identifiers in the body
  against the URL. A PATCH can leave them out.
- `Patch` also changes a Session. `Apply` adds the `charging_periods` of the
  patch to the existing ones, as the spec says.
- `tokens`: the requests of the Sender Interface, GET list and POST authorize,
  and `ParseSender`, which reads them. Without `type`, the type is `RFID`.
- `tokens`: the requests of the Receiver Interface, GET, PUT and PATCH, and
  `ParseReceiver`, which reads them and checks the identifiers and the type in
  the body against the URL. A PATCH can leave them out.
- `Patch` also changes a Token.
- `tariffs`: the request of the Sender Interface, GET list, and `ParseSender`,
  which reads it.
- `tariffs`: the requests of the Receiver Interface, GET, PUT and DELETE, and
  `ParseReceiver`, which reads them and checks the identifiers in the body
  against the URL.
- `cdrs`: the request of the Sender Interface, GET list, and `ParseSender`,
  which reads it.
- `cdrs`: the POST of the Receiver Interface, and `ParseReceiver`, which reads
  it.
- `cdrs`: the GET of the Receiver Interface. Its URL is the one that the eMSP
  gave in the header `Location`.
- `invoicereconciliation`: the request of the Sender Interface, GET list, and
  `ParseSender`, which reads it.
- `invoicereconciliation`: the requests of the Receiver Interface, GET, POST,
  PUT and DELETE, and `ParseReceiver`, which reads them and checks the
  identifiers in the body of a PUT against the URL.
- `hubclientinfo`: the request of the Sender Interface, GET list, and
  `ParseSender`, which reads it.
- `hubclientinfo`: the requests of the Receiver Interface, GET and PUT, and
  `ParseReceiver`, which reads them and checks the identifiers in the body
  against the URL.

### Bug Fixes

- `Unknown` of the PUT requests in `locations` returns a full copy. Before, a
  change of a returned value also changed the request.

### Build System

- A test reads the example URLs of the Sender Interface in the Sessions chapter
  of the spec, and builds them again.
- A test does the same with the PATCH examples of that chapter and their bodies.
- A test reads the example URLs of the Sender Interface in the Tokens chapter of
  the spec, and builds them again. Another does the same with the examples of a
  PUT and a PATCH and their bodies.
- A test does the same with the example URLs of the Sender Interface in the
  Tariffs chapter. Another checks that the example of the PUT is refused.
- Tests do the same with the URLs and the example of the CDRs chapter.
- A test does the same with the example URLs of the Sender Interface in the
  Invoice Reconciliation chapter.
- Tests do the same with the URLs and the example of the Hub Client Info
  chapter.
- `internal/request` reads an optional parameter of a query. The public API does
  not change.
- `internal/receiver` holds the code of the Receiver Interface that the modules
  share. The public API does not change.

## [v0.1.0] - 2026-12-30

### Features

- `locations`: the requests of the Sender Interface, GET list and GET object.
- `locations.ParseSender` reads the requests of the Sender Interface.
- `locations`: the GET of the Receiver Interface, and `ParseReceiver`, which
  reads it.
- `locations`: the PUT of a Location, an EVSE and a Connector.
- `locations.ParseReceiver` reads the PUT requests too. A body that does not
  match its URL is an error.
- `locations`: the PATCH of a Location, an EVSE and a Connector, which
  `ParseReceiver` reads too.
- `Patch` holds the fields that a PATCH request changes. `Apply` puts them on
  the stored Location, EVSE or Connector and checks the result as a whole.
- `ErrUnknownRequest` and `ErrMethodNotAllowed`, for a path or a method that an
  interface does not define.

### Documentation

- The plan of the library, in `docs/plans/messages-library.md`.
- Unchanged copies of the spec chapters and examples, for the tests, in
  `testdata/spec`.
- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Bug Fixes

- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff` no longer compares the module with itself when the base has no
  `go.mod`.
- CI finds a `BREAKING CHANGE:` footer also in a long list of commits.
- An annotation of CI names the right file when its name has a comma.
- `make test-fuzz` runs each target for a number of inputs, not for a time. With
  a time, Go can fail when no input failed.

### Build System

- The shared code that builds and reads the URL of a request, and reads a text
  field of a body.
- The shared Go tooling, the testing policy and the workflows of the OCPI
  engine.
- The module requires `ocpi230http` v0.3.2 and `ocpi230types` v0.3.1.

[Unreleased]: https://github.com/evcorehq/ocpi230messages/compare/v0.1.0...HEAD
[v0.1.0]: https://github.com/evcorehq/ocpi230messages/releases/tag/v0.1.0
