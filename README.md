# API declarations for the Elephant

Protobuf API declarations for the Elephant platform. Each service is defined in
a `service.proto` file and shipped with generated Go code for two protocols:
[Connect](https://connectrpc.com/) and
[Twirp](https://github.com/twitchtv/twirp), which is what the platform served
before Connect and is still served for every service outside the versioned
layout under `elephant/`.
A Connect mount also answers gRPC and gRPC-Web on the same paths, but only from
inside the cluster — see [Other languages](#other-languages).

Consuming the Go code needs Go 1.27 or later.

## The APIs

| API | Package | Description | Declaration |
| --- | --- | --- | --- |
| **Repository** | `elephant.repository` | The core document store. Read, write, validate, lock, and delete documents; query the event log; manage statuses and workflows; configure schemas, document types, and metrics. | [proto](repository/service.proto) |
| **Repository socket** | `elephant.repositorysocket` | WebSocket protocol for live document access — authenticate a connection, fetch and subscribe to sets of documents, and receive update/removal events as they happen. | [proto](repositorysocket/service.proto) |
| **Index** | `elephant.index` | Search and index management. Query and multi-search indexed documents, inspect mappings, manage subscriptions, and administer search clusters and index sets (reindexing, status). | [proto](index/service.proto) |
| **Spell** | `elephant.spell` | Spelling and language tooling. Check text and get suggestions, manage custom dictionaries (words and phrases) and pattern-matching rules. | [proto](spell/service.proto) |
| **Replicant** | `elephant.replicant` | Document replication between repository instances. Configure replication targets that follow a source repository's event log and replicate documents onward. | [proto](replicant/service.proto) |
| **User** | `elephant.user` | Per-user settings and messaging. Store user settings documents and key-value properties, and push and poll user messages. The target user is taken from the bearer token's `sub` claim. | [proto](user/service.proto) |
| **User v1** | `elephant.user.v1` | The notification feed, the inbox, document comments and the user service's schemas. Stream and list the caller's notifications, subscribe users to documents, and ingest events about documents from producers (`NotificationsService`); send, read and hide durable messages to users, units and orgs (`InboxService`); keep comment threads on repository documents (`CommentsService`); register and activate the schema generations that settings, inbox messages and comments are validated against (`ConfigurationService`). | [proto](elephant/user/v1/service.proto) |
| **Collab** | `elephant.collab.v1` | Collaborative editing. Materialize live Y.Doc state into repository versions, manage freezes and sketches, inspect and administer sessions, and edit live over the `Collaborate` stream (`CollaborationService`); poll persistent document sets, shared lists of the documents of a bounded type kept up to date by collab (`DocumentSetService`). | [protos](elephant/collab/v1/) |
| **Tables** | `elephant.tables.v1` | Tabular data owned by documents: databases, schemas, rows and read-only SQL, live changes over `Watch`, snapshots and publications, imports, and a coarse event log. | [proto](elephant/tables/v1/service.proto) |
| **Stream** | `elephant.stream.v1` | Live events and their media, served by elephant-stream. The event lifecycle (`ControlService`), signed playback URLs and downloads (`PlaybackService`), clips (`ClipService`), audio for transcription (`AudioService`), transcripts (`TranscriptService`), chunked uploads (`UploadService`) and the photo outbox (`PhotoService`). | [protos](elephant/stream/v1/) |
| **Delegate** | `elephant.delegate.v1` | Tokens for the Elephant CMS app's native shell, served by elephant-delegate. Every token is derived from the caller's own and carries no more power than it. | [proto](elephant/delegate/v1/service.proto) |
| **Environment** | `elephant.environment.v1` | Newsroom client installations, served by elephant-environment, one environment per deployment. Revisions of the environment's identity, plugin set, flags, targets and host settings, numbered into the generations collab runs, the long poll and host reports the chrome BFF uses (`EnvironmentsService`), writes, validation, resolution, the publisher allow-list and retiring generations for administrators (`EnvironmentAdminService`), and the deployment's config source, the git repository its configuration is kept in, with the service's own deploy key for it and the plans of its commits (`ConfigSourceService`). | [protos](elephant/environment/v1/) |

The [`newsdoc`](newsdoc/newsdoc.proto) package carries the shared NewsDoc
document model used across the services. It is generated from the
[`github.com/ttab/newsdoc`](https://github.com/ttab/newsdoc) module.

`elephant.repositorysocket` declares only message types, so it has no clients
and no `…connect` package.

`elephant.collab.v1` and `elephant.tables.v1` are Connect-only, and are not
on the plain protobuf service interface. Both declare streams — collab the
bidirectional `Collaborate`, tables the server streams `DataService.Watch` and
`EventsService.WatchEvents` — which an interface returning a single response
has no room for, so neither Twirp nor the Connect adapters are generated for
them: there is no `/twirp/` mount and no `New<Service>ServiceClient`. Their
clients and handlers are connect-go's own, described under
[Connect clients](#connect-clients). Collab was the first declaration in the
versioned layout, `elephant/collab/v1/`, which is where new services go.

`elephant.stream.v1` and `elephant.delegate.v1` are in the versioned layout
too, and so are Connect-only in the same way: no Twirp and no plain interface,
only connect-go's clients and handlers in `streamv1connect` and
`delegatev1connect`. `elephant.stream.v1` is spread over several files, one
per service, rather than a single `service.proto`.

`elephant.user.v1` is Connect-only for the same reason as collab: its
`NotificationsService` declares the server stream `Stream`.

`elephant.environment.v1` declares no stream, but is in the versioned layout
and so is Connect-only all the same: `environmentv1connect` holds
connect-go's `New<Service>Client` and `New<Service>Handler` for
`EnvironmentsService` and `EnvironmentAdminService` (`service.proto`) and
`ConfigSourceService` (`config_source.proto`), and nothing else.

## Using the APIs

### Go

Add the module and import the package for the service you need.

```bash
go get github.com/ttab/elephant-api@latest
```

Each service package holds the messages and the plain service interface, which
is the contract both protocols are expressed in:

```go
Get(ctx context.Context, req *repository.GetDocumentRequest) (*repository.GetDocumentResponse, error)
```

#### Connect clients

The Connect clients live in a `<package>connect` subpackage and return that same
plain interface, so they are drop-in replacements for the Twirp clients:

```go
import (
	"github.com/ttab/elephant-api/repository"
	"github.com/ttab/elephant-api/repository/repositoryconnect"
)

// client is an *http.Client that carries the bearer token, usually one built
// by oauth2.NewClient.
var docs repository.Documents = repositoryconnect.NewDocumentsServiceClient(
	client, "https://repository.api.tt.se")
```

`New<Service>ServiceClient` takes the base URL of the server, not a per-service
path. The constructors, one pair per service:

| Package | Clients and handlers |
| --- | --- |
| `repository/repositoryconnect` | `Documents`, `Schemas`, `Workflows`, `Metrics` |
| `index/indexconnect` | `Management`, `SearchV1` |
| `spell/spellconnect` | `Check`, `Dictionaries`, `Rules` |
| `user/userconnect` | `Settings`, `Messages` |
| `replicant/replicantconnect` | `Replication` |

`New<Service>ServiceHandler(svc, opts...)` is the server side. It takes an
implementation of the plain interface and returns the mount path together with
the handler, which is the pair `elephantine`'s API server registers.

The same packages also carry connect-go's own generated `New<Service>Client` and
`New<Service>Handler`, which speak in `*connect.Request[T]` and
`*connect.Response[T]`. The `Service` infix is what distinguishes the plain
adapters from them. Use the adapters unless you need per-call access to headers.

`elephant/collab/v1/collabv1connect` carries only those:
`NewCollaborationServiceClient` and `NewCollaborationServiceHandler` are
connect-go's, there is no plain interface to adapt to, and a caller reads and
writes `*connect.Request[T]` and `*connect.Response[T]` directly. The
`Collaborate` stream is bidirectional, so a client for it needs an HTTP/2
transport; the unary RPCs on the same service do not.
`NewDocumentSetServiceClient` and `NewDocumentSetServiceHandler` are the same
shape. `Poll` streams from the server only, so it works over HTTP/1.1 as well,
and from a browser with connect-web.
`elephant/user/v1/userv1connect` is the same shape, with
`NewNotificationsServiceClient` and `NewNotificationsServiceHandler`,
`NewInboxServiceClient` and `NewInboxServiceHandler`,
`NewCommentsServiceClient` and `NewCommentsServiceHandler`, and
`NewConfigurationServiceClient` and `NewConfigurationServiceHandler`.

`elephant/tables/v1/tablesv1connect` is the same: connect-go's
`New<Service>Client` and `New<Service>Handler` for each of `DatabasesService`,
`SchemaService`, `DataService`, `SnapshotsService`, `ImportsService` and
`EventsService`, and nothing else. Its streams are server streams, which
Connect also carries over HTTP/1.1, so they need no HTTP/2 transport.

#### Twirp clients

`New<Service>ProtobufClient` and `New<Service>JSONClient` are unchanged and
still generated. Nothing about them, or about the `/twirp/` paths, has changed.

### Other languages

Both protocols speak JSON over HTTP `POST` and are served side by side, on
different paths:

| Protocol | Path | Content types |
| --- | --- | --- |
| Connect | `/elephant.repository.Documents/Get` | `application/json`, `application/proto` |
| Twirp | `/twirp/elephant.repository.Documents/Get` | `application/json`, `application/protobuf` |

Connect clients send a `Connect-Protocol-Version: 1` header, and
`Connect-Timeout-Ms` sets a deadline; the servers do not require either, so a
plain `curl` or `fetch` works.

A Connect mount also answers gRPC and gRPC-Web on those same paths, selected by
content type, but **that reach ends at the cluster**: the platform's ingress
speaks HTTP/1.1 to its targets, so neither protocol is reachable from outside.
They are a supported way for one service to call another inside the cluster,
and nothing more. gRPC-Web is in particular not a browser protocol here — a
browser client uses Connect, which is what `@connectrpc/connect-web` speaks by
default.

**A Connect JSON response spells its fields differently from a Twirp one.**
Twirp marshals with `protojson` and `UseProtoNames: true`, so its responses
carry the names the `.proto` declares — `{"document_uuid": "…"}`. Connect's
codec is `protojson` with its default options, which spell the same fields in
lowerCamelCase — `{"documentUuid": "…"}`. Nothing else about the encoding
differs: both omit unpopulated fields, both render an enum as its name and a
`google.protobuf.Timestamp` as an RFC 3339 string, and requests are unaffected
because `protojson` unmarshalling accepts both spellings on both stacks. A
hand-written JSON caller that changes only the path prefix therefore reads
`undefined` for every multi-word field; the generated clients — Go,
`@protobuf-ts`, `connect-es` — parse into the generated types and see nothing.

The services are reachable at `https://<service>.api.tt.se` in production and
`https://<service>.api.stage.tt.se` in staging. There is no OpenAPI
specification: the `.proto` file is the declaration, and a non-Go consumer
generates its client from it with its language's Connect or protobuf tooling.

### Errors

The two protocols share the error codes but not the body. Twirp:

```json
{"code": "not_found", "msg": "no such document", "meta": {"uuid": "..."}}
```

Connect:

```json
{
  "code": "not_found",
  "message": "no such document",
  "details": [{"type": "elephantine.rpc.ErrorMeta", "value": "<base64 Any>"}]
}
```

`msg` is `message`, and Connect has no free-form meta map in the body. The
key/value metadata the Twirp errors carry travels as an `elephantine.rpc.ErrorMeta`
error detail instead, which Go callers read with `rpc.Meta(err)` from
[`elephantine/rpc`](https://github.com/ttab/elephantine) and other clients read
with their Connect implementation's `findDetails`. The message is byte for byte
the same on both stacks.

The HTTP status differs for three codes: `canceled` is 499 rather than 408,
`deadline_exceeded` is 504 rather than 408, and — the one that matters, since
document locks and workflow rules return it — `failed_precondition` is **400**
on Connect where Twirp sends 412. Read the code from the body rather than the
status.

This module declares the messages and nothing else: it does not depend on
`elephantine`, so the generated code imports only `connectrpc.com/connect` and
the message packages. Header propagation, error helpers and interceptors come
from `elephantine/rpc`.

## Working in this repo

The Protobuf, Connect and Twirp artifacts are generated through
[mage](https://magefile.org/) targets from [`ttab/mage`](https://github.com/ttab/mage).
The compiler is [buf](https://buf.build/) and every plugin is pinned there and
run as `go run <module>@<version>` — there is no Docker image and nothing is
installed or taken off `PATH`. A generator version moves when `ttab/mage` is
bumped. Run all targets from the repository root.

| Target | Purpose |
| --- | --- |
| `mage rpc:generate` | Regenerate the Go, Connect and Twirp artifacts for every service. |
| `mage rpc:stub <app> <service> <method>` | Scaffold a new service proto. |
| `mage newsdoc` | Regenerate the NewsDoc proto and conversion code from the newsdoc module, then regenerate every service. |
| `mage options` | Compile the custom method options in `elephant/api/v1/options.proto`, which `rpc:generate` doesn't discover since it declares no service. Run it before `rpc:generate`. |

Per service directory, generation writes `service.pb.go` (messages),
`service.twirp.go` (the Twirp clients, server, and the plain service interface),
and `<package>connect/service.connect.go` plus
`<package>connect/service.elephant.go` (the Connect clients and handlers, and
the adapters that put them on the plain interface).

What a directory gets is decided by its layout, and there are two.
`<service>/service.proto` is the flat layout every service here grew up in, and
it is dual stack: all four files. A declaration whose own directory is a
version — `elephant/collab/v1/service.proto` — is Connect on connect-go's own
interface, and generates the messages and `service.connect.go` and nothing
else, since a streaming method cannot be expressed on the plain interface that
`protoc-gen-twirp` and `protoc-gen-elephant-rpc` write against. The versioned
layout is what `mage rpc:stub` scaffolds and what a new service uses; buf's
directory-match rule is what ties `elephant.collab.v1` to
`elephant/collab/v1/`.

`protoc-gen-elephant-rpc`, the plugin that writes the `service.elephant.go`
adapters, lives in `elephantine` and is pinned by `ttab/mage` like the other
generators, so `mage rpc:generate` needs nothing else. To try a plugin change
against this repository before it is pinned, point `ELEPHANT_RPC_PLUGIN` at an
elephantine checkout.

To change an API, edit its `service.proto`, regenerate, and commit the proto
together with the regenerated files.

A method that only reads carries `option idempotency_level =
NO_SIDE_EFFECTS;`, and clients rely on it to tell reads from writes, so the bar
is that a call changes nothing a later call by anyone could observe: no stored
data, lock, server-side cursor, job, message, or token or signed URL minted.
When in doubt, leave a method unmarked. The option also lets the Connect
handler of a unary method accept the call over HTTP GET; a Connect client only
uses GET when it is built with `connect.WithHTTPGet()`.

A method that reads unless the request asks for something more carries
`option (elephant.api.v1.writes_when) = "<field>";` instead, once per field,
from `elephant/api/v1/options.proto`. `Documents.Get` names `lock` and
`SearchV1.Query` names `subscribe`. A call has no side effects when every named
field is unset, and is a write when any of them is set. Such a method must not
also be marked `NO_SIDE_EFFECTS`, since a GET that sets one of the fields would
then write. A field qualifies only if leaving it unset means the call changes
nothing at all; a method whose side effect happens regardless stays unmarked.

## Releasing

A release is a git tag and nothing else — there is no version file and nothing
is stamped with the version. From a clean tree on `main`, with the generated
files up to date (`mage rpc:generate` produces no diff), cut `vX.Y.Z`:

```bash
git tag vX.Y.Z
git push origin vX.Y.Z
```

The generators this module is built with are released: `ttab/mage` v0.13.1
runs buf and the plugins at pinned versions and pins `protoc-gen-elephant-rpc`
to elephantine v0.29.0, so the generated code in a tag is reproducible from
released code. Keep it that way: a `ttab/mage` requirement that is a
pseudo-version of a branch is a reason not to tag, since the branch can be
force-pushed out from under the tag.

## License

Licensed under MIT, the document schema is adapted from https://github.com/navigacontentlab/navigadoc/blob/88d257b9dfed8e192bbfd106042b2974343f9cc1/rpc/document.proto
