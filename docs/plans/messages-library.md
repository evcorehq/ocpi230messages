# Plan: the OCPI 2.3.0 messages library

- Status: Accepted
- Date: 2026-12-30

**Goal:** describe every request of the nine functional modules of OCPI 2.3.0
Edition 2, for the platform that sends it and for the platform that receives it:
the method, the URL, the parameters, the body, and the rules between them.

**Why now:** the Locations module (M4) is the first that needs these requests.
The modules of M5 need the rest.

**Exit gate:** each request that the spec defines is built, read back, and gives
the same values. The library reads every example URL and every PATCH example of
the spec. A test compares the parameters with the tables of the spec.

**Source:** [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), tag
`v2.3.0-ed2`, commit `32a74ae`: the chapters of the nine modules, and Transport
and format.

## Decisions

The maintainer accepted these choices on 2026-12-30.

| # | Question | Decision | Reason |
| --- | --- | --- | --- |
| D1 | One package, or one for each module? | One package for each module, such as `locations` and `tokens` | Each module of the engine is its own repository and needs one package. The names stay short: `locations.PutEVSE`. `ocpp21messages` also has a package for each message |
| D2 | How is a PATCH held? | As the JSON fields that it changes. `Apply` puts them on the stored object and checks the result as a whole | See [PATCH](#patch) |
| D3 | A body that does not match its URL | An error | For `country_code` and `party_id` the spec says "SHALL be the same value". For the other identifiers, the tables define the URL value as the identifier of the object |
| D4 | `null` in a PATCH | The same as a field that is left out: unchanged. The caller can see which fields were `null` | Terminology treats `null` and a missing field alike, and Locations says that PATCH is "not suitable to remove information" |
| D5 | Versions and Credentials | Not here | They have no parameters and the spec defines no structure for their URLs. `ocpi230http` has their objects |

## Scope

37 requests in nine modules. The Locations chapter describes two of them, the
list and the object, as one GET method.

| Module | Sender Interface | Receiver Interface |
| --- | --- | --- |
| Locations | GET list, GET object | GET, PUT, PATCH |
| Sessions | GET list, PUT charging preferences | GET, PUT, PATCH |
| CDRs | GET list | GET, POST |
| Invoice Reconciliation | GET list | GET, POST, PUT, DELETE |
| Tariffs | GET list | GET, PUT, DELETE |
| Tokens | GET list, POST authorize | GET, PUT, PATCH |
| Commands | POST result | POST command |
| Charging Profiles | POST result, PUT active profile | GET, PUT, DELETE |
| Hub Client Info | GET list | GET, PUT |

Not in this library:

- objects and the rules between their fields: `ocpi230types`;
- headers, pagination, the response format and the JSON of an object:
  `ocpi230http`;
- clients, servers, storage, and the check that a party may use a URL: the
  engine and its modules;
- the new `last_updated` that a Receiver sets on the parents of an EVSE or a
  Connector: the Locations module, because it needs the stored object;
- the Payments and Bookings modules, which are on separate branches of the spec;
- OCPI 2.2.1 and 2.1.1: their own libraries.

## Design

The names below are a sketch of the API. Each pull request can adjust them.

### Sending

```go
request, err := locations.NewPutEVSE(locations.PutEVSEFields{
    CountryCode: country, PartyID: party, LocationID: id, EVSE: evse,
})
request.Method()             // "PUT"
request.URL(endpoint)        // the endpoint URL from the version details
request.Body()               // JSON, or nil without a body
```

### Receiving

```go
request, err := locations.ParseReceiver(method, path, query, body)
switch request := request.(type) {
case locations.PutEVSE:      // request.EVSE(), request.LocationID()
case locations.PatchEVSE:    // request.Patch().Apply(stored)
}
```

- `path` is the escaped part of the URL after the endpoint URL. The caller cuts
  it off, because only the caller knows its own endpoint URL.
- One function for each interface, because the same path means a different thing
  on the Sender and on the Receiver Interface.
- A path that the interface does not define wraps `ErrUnknownRequest`. A method
  that the spec marks "n/a" wraps `ErrMethodNotAllowed`. The caller answers.
- Every other fault is a `*types.ValidationError`, with the name of the
  parameter. All faults come back at once. Errors never hold the refused value.

### URLs

- There is exactly one `/` between the endpoint URL and the first segment, with
  or without a `/` at the end of the endpoint URL.
- Each identifier is escaped as one path segment, so a `/` or a `?` in an
  identifier stays inside it.
- A list is read with or without a `/` at the end of its path.
- `response_url` is escaped as a query value.

### PATCH

The spec has a PATCH for five objects: Location, EVSE, Connector, Session and
Token.

| | Approach | For | Against |
| --- | --- | --- | --- |
| A | Keep the JSON fields. `Apply` puts them on the JSON of the stored object, and `ocpi230http.Decode` checks the result | Little code. The rules between fields run on the result, which is what they are about. Unknown fields are kept | A bad value shows up in `Apply`, not when the request is read |
| B | One class for each object, with every field optional | A bad value shows up when the request is read | 86 fields in five more classes, and the JSON code for them. The rules between fields still need the stored object |

**Decision: A.** The Receiver needs the stored object in any case: without it,
the spec wants the client to do a PUT.

Rules:

- `last_updated` is required and must be a DateTime. This is checked when the
  request is read.
- A field in the request replaces the whole field of the object. The spec
  defines no way to change a part of a list or of a nested object.
- `charging_periods` of a Session is the exception. The spec: the periods are
  added to the existing ones, and an empty list changes nothing.
- An identifier in the body must match the URL (D3). So a PATCH cannot rename an
  object.

### Commands

The `command` in the URL decides the class of the body: `START_SESSION` has a
`StartSession`. `CommandType` is an OpenEnum, so a Receiver can get a command
that the spec does not list. The library then returns the command and the body as
JSON, and the caller can answer `NOT_SUPPORTED`.

### Results

The results of Commands and Charging Profiles, and the GET of a CDR, go to a URL
that the other platform gave earlier. The library uses that URL as it is and
adds nothing.

## Known gaps

When the spec contradicts itself or is silent, the library enforces nothing and
records the gap in the godoc, unless the table says otherwise.

| Gap | What the library does |
| --- | --- |
| `{commands_endpoint_url}{command}`, `{tokens_endpoint_url}{token_uid}` and `{chargingprofiles_endpoint_url}{session_id}` have no `/` between the parts. The other modules have one, and all examples do | One `/` |
| The structure of a list URL has no `/` before the `?`, but all examples do | Writes none, reads both |
| `date_from` is required for Sessions and optional for the other lists, but two example URLs of the Sessions list do not have it | Follows each table: a list of Sessions without `date_from` is an error |
| The structure of the Invoice Reconciliation Receiver URL has no segments, but its tables require three for GET, PUT and DELETE | Follows the tables. POST has none |
| Transport and format says "POST is not supported" for Client Owned Objects. Invoice Reconciliation calls itself one and has a POST | Has the POST |
| The structure of the Hub Client Info list names `{locations_endpoint_url}` | Uses the endpoint URL of `hubclientinfo` |
| The table of the PUT of a ClientInfo describes its parameters as those "of the eMSP sending this PUT request to the CPO system", but the Hub sends it | Follows the example and the table of the GET: they are those of the ClientInfo object, and must be the same in the body |
| The example of a PUT of a ClientInfo has a comma after its last field, and no `last_updated`, which is required | Refuses it |
| The method table of the Charging Profiles Sender Interface lists PUT twice, once as "n/a" | Has the PUT, which has its own section |
| The example of GET ActiveChargingProfile has a `response_url` that is not escaped | Writes it escaped. Reads both, but an unescaped `&` ends the value |
| Nothing says how to escape an identifier in a URL | Percent-encoding, as RFC 3986 defines |
| The identifiers `.` and `..` are valid CiStrings, but HTTP software removes such segments | Refuses to build the URL, because the request would reach another object |
| An empty text is a valid CiString, but as a segment of a URL it names no object | An error, when the URL is built and when it is read |
| The example of a PUT, "add an EVSE", leaves out required fields of the Connector, and its `physical_reference` is a number | Refuses it: "When not all required fields are specified, the object may be discarded" |
| The example of a PUT of a Tariff has `NL/TNM` in its URL and `DE` and `ALL` in its body, and no `last_updated`, which is required | Refuses it: "This SHALL be the same value" |
| The Tariff in the example of a CDR has no `tax_included`, which is required | Refuses it |
| OCPI defines no structure for the URL of a CDR on the Receiver Interface | Sends a GET to the URL that the eMSP gave. `cdrs.ParseReceiver` reads only the POST, because only the eMSP can read its own URLs |
| Country codes and identifiers ignore case, but nothing says so for a URL | Compares body and URL without case |

## Inputs that need a test

1. A `location_id` with `/`, `?`, `%` and a space is the same after building and
   reading.
2. A Connector URL without an EVSE cannot be built.
3. A PUT to `/be/bec/LOC1` with `BE` and `BEC` in the body is accepted. `NL` in
   the body is an error.
4. A PATCH without `last_updated` is an error, for each of the five objects.
5. A Session PATCH with one charging period keeps the existing ones and adds
   one. With `[]` it changes none.
6. A PATCH with an unknown field returns that field and does not fail.
7. A PATCH that breaks a rule between two fields fails in `Apply`, and the stored
   object is unchanged.
8. A Token request without `type` gives `RFID`, the default of the spec.
9. An unknown command returns its body as JSON.

## Speed

| Benchmark | Input |
| --- | --- |
| `BenchmarkParseReceiver` | The PUT of an EVSE, from the spec |
| `BenchmarkPatchApply` | The status of an EVSE, the most frequent update |

## Constraints

- Go 1.26. The only dependencies are `ocpi230types` and `ocpi230http`.
- Unit and functional tests only: there is no database and no network. The
  coverage floor is 90%.
- Tests come first: write the test, watch it fail, then write the code.
- Each parser has a fuzz target.
- Each pull request has at most 500 changed lines. Exceptions: the shared
  tooling and the copies of the spec.

## Tasks

Each task ends with `make check`, the godoc, the README and a line in
`CHANGELOG.md`.

### Release v0.1.0: Locations, for M4

- [x] **1. Tooling and this plan.**
- [x] **2. Spec copies.** The chapters and the examples, in `testdata/spec`,
  unchanged, with the copyright notice.
- [x] **3. URLs and parameters.** The code that the packages share.
- [x] **4. Locations.** GET list, GET object, and the GET and PUT of the Receiver
  Interface.
- [x] **5. PATCH.** The shared code, and the PATCH of Location, EVSE and
  Connector.

### Release v0.2.0: the modules that push objects

- [x] **6. Sessions**, with the added charging periods and the preferences.
- [x] **7. Tokens**, with the authorization request.
- [x] **8. Tariffs and CDRs.**
- [x] **9. Invoice Reconciliation and Hub Client Info.**

### Release v0.3.0: the modules with results

- [ ] **10. Commands.**
- [ ] **11. Charging Profiles.**
- [ ] **12. Exit gate.** Every example of the spec, and every parameter of its
  tables.

The maintainer signs each release tag. v1.0.0 follows when M4 and M5 have used
the library between two engines.
