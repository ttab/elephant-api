# Changelog

Everything from v0.25.0 onwards is documented here; earlier releases are not
reconstructed. The entries are derived from the release tags, and the linked
pull requests hold the detail.

## [v0.36.0] - Unreleased

**Breaking (environment API):** a deployment of elephant-environment is
now the environment, so `elephant.environment.v1` names none. `id` is
deleted from every request, `Plan.environments` and `Plan.not_held`
become one `Plan.environment`, and `Apply.revisions` becomes one
`Apply.revision`; `EnvironmentPlan.id` and `AppliedRevision.environment`
are deleted. `EnvironmentContent.services`,
`HostSettings.observability_collector` and `Identity.label` are deleted:
they are the deployment's configuration, and the label is answered in the
new `GetEnvironmentResponse.label`. The format floor, lowering and the
owner, configuration and session reports are deleted with their fields
(`lower` on every write and on `Apply`, `lowers`, `lowerings`,
`sessions_hit`, `raises_floor`, `format_floor`, `Revision.lowered`,
`GetEnvironmentResponse.owner`, `ReportRequest.owner`, `configuration` and
`sessions`, `ReportResponse.decided`) and the messages `Lowering`,
`OwnerState`, `OwnerReport`, `ConfigurationReport` and `SessionCounts`;
`Report` carries the host manifest only. Nothing is reserved, and the
fields that remain are renumbered, so this release cannot talk to
elephant-environment v0.1.x: chrome, eleconf and elephant-environment move
to it together, with elephant-environment v0.2.0.

**Environment, generations:** a revision that changes the environment's
configuration is pending while elephant-environment registers it with
collab. `Revision` gains `generation`, `registration` and `exclusive`;
`ValidateEnvironmentResponse` gains `new_generation` and `exclusive`;
`ResolveResponse` gains the user's `configuration_id` and `exclusive`;
`GetEnvironmentResponse` gains `collab`, the generations the instance held
when last read; and `EnvironmentAdminService` gains `RetireGenerations`.
`AbandonRevision` is refused with `registration_in_flight` while an offer
may still be in flight.

**Collab, generations:** a collaborative session runs one configuration,
the core module and the plugins' mirror parts, for its whole life, and a
page declares the configuration its codecs run in
`Subscribe.configuration_id`. The environment service registers the
environment's configurations as numbered generations with
`RegisterGeneration`, under the new `collab_configuration` scope, and
`GetGenerations` reads them. Against v0.35.4 the change only adds: a
client that declares nothing is generation 0, and is served as today while
nothing is registered. A client that declares a configuration has to
handle the new closes `generation_refused` and `generation_handover`, the
`session_terminated` reasons `superseded` and `exclusive_idle`, the
`lineage_mismatch` reasons `superseded` and `exclusive_closed`, the update
refusal `handover_in_progress`, and the events `generation_handover` and
`generation_handover_postponed`, all documented on
`CollaborateResponse`.

Changes:

- Collab: `CollaborationService` gains `RegisterGeneration` and
  `GetGenerations`, with the messages `MirrorGeneration`, `MirrorCore` and
  `MirrorPin`, whose fields and numbers are
  `elephant.environment.v1.Pin`'s.
- Collab: `GetMirrorResponse`, `DescribeMirrorResponse`,
  `RenderFieldResponse`, `StageBlocksResponse` and `RegisterMirrorResponse`
  gain `generation`, the configuration that answered, and
  `DescribeMirrorRequest` and `StageBlocksRequest` gain `configuration_id`,
  so a page on a lower generation or an exclusive configuration stages
  with its own rules.
- Collab: `Snapshot`, `BulkSnapshot` and `BeginPublish` are refused with
  `handover_in_progress` while a session is being handed over.
- Collab: `CollaborationService` gains `AbandonCollaborativeSession`, under
  `collab_admin`, which closes a session whose eviction is held without its
  final save: `superseded`, with no version and no state, once its archive
  holds every update, answering the archive prefix to restore from.
- Collab: `RegisterGenerationRequest` gains `parts`, the plugins' mirror
  parts of the configuration as `MirrorPart` (plugin id, version, pin), so
  the service computes the configuration id over them as the environment
  service does.
  `CollaborativeSession` gains `abandoned_by` and `abandon_reason`.
- Collab: `Subscribe` gains `adopt_session_configuration`, for a client
  that runs no codecs of its own and stages only through `StageBlocks`:
  it joins the open session at that session's configuration, never
  claiming a handover, and only with no session open starts one at
  `configuration_id`, or the current generation when that is empty.
  `Synced` gains `configuration_id`, the configuration of the session
  the subscription is in, to name to `DescribeMirror` and `StageBlocks`.
- Collab: `DescribeMirrorRequest.configuration_id` and
  `StageBlocksRequest.configuration_id` take the reserved value
  `generation-0`, which names generation 0, the `RegisterMirror` modules,
  whatever is registered (empty still names the current generation); a
  client told an empty `Synced.configuration_id` passes it. `Subscribe`
  and `RegisterGeneration` refuse it. A subscriber with
  `adopt_session_configuration` now joins a generation-0 session while a
  generation is current, and with no session open resumes the document's
  last evicted session at that session's configuration where a page of it
  would.

## [v0.35.4] - 2026-12-18

- Every method that only reads is marked `idempotency_level =
  NO_SIDE_EFFECTS`, so a client can tell reads from writes, and a Connect
  handler accepts those unary calls over HTTP GET. A method that reads unless
  a request field asks for more names the field with the new
  `(elephant.api.v1.writes_when)` option instead: `Documents.Get` names `lock`
  and `SearchV1.Query` names `subscribe`. See
  [working in this repo](README.md#working-in-this-repo). (#109)

## [v0.35.3] - 2026-12-17

- Dependency upgrades: mage to v0.17.2. (#108)

## [v0.35.2] - 2026-12-16

- Stream: `ControlService` gains `WatchEvents`, a server stream that follows
  the listing of a planning document or one of its assignments: the whole
  listing first, then the events that are new or have changed and the ids of
  those that have left it. It shows what `ListEvents` would show the caller.

## [v0.35.1] - 2026-12-16

**Repository, persistent document sets:** `Documents` gains
`EvaluateSets`, a stateless long poll that evaluates the eventlog against
document set specs, each with its own `after`, type, labels, optional
status, timespan, subset and principal. It answers with a match or no
match per event and spec, and per-spec errors such as
`require_bounded` refusing a type that is not a bounded collection. It
requires the new `docset_evaluate` scope, and every principal must be the
caller's own subject or unit unless the caller has `doc_read_all` or
`doc_admin`. `ListDocumentsSelector` gains `labels`, and
`ListDocumentsRequest` gains `principal`, to list as a grantee under the
same rules, and `require_bounded`.

**Collab, persistent document sets:** the new `DocumentSetService` serves
sets that elephant-collab keeps up to date in Redis and shares between
every consumer asking for the same definition. `Poll` is a
server-streaming long poll: a header per set, then a reset and member
pages or changes, with a cursor after each batch.

## [v0.35.0] - 2026-12-08

**Breaking (user API):** `Comments` and `Configuration` leave
`elephant.user`. They are now `elephant.user.v1.CommentsService` and
`elephant.user.v1.ConfigurationService`, on Connect only, with the same
RPCs, messages and field numbers, and `SchemaUsage` moves with them. The old
package keeps `Settings` and `Messages`. Switch to `userv1connect`'s
`NewCommentsServiceClient` and `NewConfigurationServiceClient` (and the
matching handlers), served under `/elephant.user.v1.CommentsService/` and
`/elephant.user.v1.ConfigurationService/`.

Changes:

- `Comments` and `Configuration` move from `elephant.user` to
  `elephant.user.v1` as `CommentsService` and `ConfigurationService`. (#105)

## [v0.34.3] - 2026-12-08

- Delegate: `PublicKey` gains `alg` and `pub`, so a device key can be a
  composite AKP key (`kty` `AKP`, `alg` `ML-DSA-65-ES256`, `pub` the
  base64url ML-DSA-65 public key followed by the P-256 point). An EC key
  still sets `kty`, `crv`, `x` and `y`. elephant-delegate binds tokens to
  `ML-DSA-65-ES256` keys only. (#104)
- Stream: the documentation of `ACLEntry.uri` and `EventAccess.acl` now
  says what elephant-stream v1.2.1 accepts, any URI matched exactly against
  the caller's `sub` and `units`, such as `keycloak://user/{id}`, rather than
  only `core://user/` and `core://unit/`.

## [v0.34.2] - 2026-12-04

**Stream, event access:** an event can be kept private to its creator, or
shared with chosen colleagues and units, rather than always following its
planning document. `EventAccess` holds `acl`, a list of `ACLEntry` grants
(a `core://user/` or `core://unit/` URI with `r` and `w`; at most 10, no
duplicates, never the creator), and `planning_access`, whether the event is
shared with the planning document; the creator always has `r` and `w`.
`CreateEventRequest` and `CreateRecordingRequest` gain an optional
`access`, without which an event is shared as today. `CreateEventRequest`
gains `predecessor_id`, so a successor event keeps its predecessor's
access; it is refused together with `access`. `Event` gains `acl` and
`planning_access`, and `ControlService` gains `SetEventACL`, for the
creator (also from a bound token) and `stream_admin`. A private event never
goes on air, and `SetEventACL` refuses to make an event private while it is
on air or has aired copies. A client must read the access back from the
returned `Event` before showing an event as private. The access rules of
`ControlService`, `PlaybackService`, `ClipService` and `AudioService` are
now documented in terms of the event's access; a master or recording upload
also needs write on its event; and playback, download, clip and master URLs
for an event with `planning_access` off live at most 15 minutes, whatever
`ttl_seconds` asks for.

**Stream, redactions:** an event's owner can hide stretches of it from
everyone it is shared with. `ControlService` gains `RedactStretch`,
`LiftRedaction`, `AdjustRedactions` and `ListRedactions`, for the owner and
`stream_admin` only. Redacting is refused with `failed_precondition` until
an event has ended and once it has ever been shared (`Event.redactable`);
after sharing, `AdjustRedactions` may only shrink what is redacted. `Event`
gains `redacted`, `shared_version` and `shared_version_revision`. Everyone
else gets a shared version under `/v/{event}/`, reported as
`SHARED_VERSION_STATE_PENDING` on `GetPlaybackURLs`, `GetDownloadURLs` and
`GetEventFiles` until it is built, while a clip of it waits with
`Clip.waiting_for_shared_version`: clients need a "preparing" state. Their `GetDownloadURLs` paths are the shared version's own,
`full/v{revision}.mp4`, `clips/v{revision}/{start}-{end}.mp4` and
`preview/v{revision}/…`. Its files carry `FileCut` cut lists, transcript
reads replace redacted words with a `RedactionPlaceholder` (`redacted`),
and the owner's reads list `redactions`. For an event with redactions, `GetMasterURLs` is
the owner's and `stream_admin`'s only, and so is `StreamAudio` besides
`stream_audio_read` services.

## [v0.34.1] - 2026-12-04

**Collab, freeze reasons:** a session a freeze ended now says who froze
the document and why. `SessionEnded` gains `freeze`, a `SessionFreeze`
carrying the frozen `version`, `frozen_by` and the `statuses` the
publish set, such as `usable` or `withheld`, when `close_reason` is
`frozen`. `FrozenState` gains `statuses` and, for a document the service
froze on subscribe, the `workflow_state` that made it.

## [v0.34.0] - 2026-12-04

**Breaking (user API):** the inbox leaves `elephant.user.Messages`:
`PushInboxMessage`, `PollInboxMessages`, `ListInboxMessages`,
`UpdateInboxMessage` and `DeleteInboxMessage` are removed with their
requests, responses and `InboxMessage`. The inbox is now
`elephant.user.v1.InboxService`, on Connect only, with `SendMessage`,
`GetMessage`, `ListMessages`, `SetReadState` and `HideMessage`. A message
is addressed by its id, as listed or carried in the feed row's meta, and a
reader with two entries for one document has two read states. There is no
poll, and delivery is on `NotificationsService.Stream`. `PushMessage` and `PollMessages` are
unchanged. `SchemaUsage.SCHEMA_USAGE_MESSAGES` is renamed
`SCHEMA_USAGE_INBOX`, same number.

Changes:

- New service `elephant.user.v1.InboxService`: durable messages to a user,
  a unit or an org, one message per recipient with read state per reader.
  Connect-go's `NewInboxServiceClient` and `NewInboxServiceHandler` are in
  `userv1connect`. (#101)
- `ListNotificationsRequest` gains `before_key` and `before_id`, so that
  with `before` a page continues exactly after the last row of the previous
  one, ordered by created, key and id. (#101)

## [v0.33.1] - 2026-12-02

**Stream, event titles:** an event can be named, such as "Interview with
the minister", so that the newsroom can tell an assignment's recordings
apart by more than their times. `Event` gains `title`, with `title_set_by`
and `title_set` saying who named it last and when, and `ControlService`
gains `SetEventTitle`, for the callers that may `FinishEvent`. The title is
trimmed, at most 200 characters and holds no control characters; an empty
one removes the name, and setting the title the event already has changes
nothing.

## [v0.33.0] - 2026-12-01

Changes:

- Notification subscriptions narrow: `SubscriptionItem` and `Subscription`
  gain `kind_prefix` (a kind or a prefix of one on label boundaries),
  `ref_uuid` (only events with a ref carrying that uuid) and `doc_only`
  (only events with no refs), all defaulting to today's meaning. Several
  subscriptions on one document by one user coexist. `UnsubscribeRequest`
  gains `items`, a list of the new `SubscriptionSelector`, for exact
  removal, and `document_uuids` now removes only the broad subscription on
  each document. `ListSubscriptions` answers in a stated order. (#99)
- `Reference.uri` is set on outgoing refs that point at a person, a
  mentioned user today, whose `uuid` is then the uuidv5 of the uri in the
  URL namespace; `Ingest` refuses a ref with a uri or the nil uuid. (#99)

## [v0.32.1] - 2026-11-30

**Environment, per tenant:** `elephant.environment.v1` now documents
elephant-environment as the per-tenant service it is deployed as: one
deployment serves exactly one organisation, and a token whose `org` claim
names another is refused with `permission_denied`, reason `wrong_org`. The
refusal reason `no_hub_client` is gone, since a deployment has one hub
client; `hub_unavailable` is now listed with the others, and `Report`
documents `unknown_owner` for an owner report naming an environment the
deployment does not hold. `GetEnvironmentResponse.org` is the organisation
the deployment serves. Only documentation comments changed; every message,
field and method keeps its shape.

**Environment, config source:** `ConfigSourceService`, in
`elephant/environment/v1/config_source.proto`, registers the deployment's
config source: the git repository, branch and folder its configuration is
kept in, at most one per deployment. Registering generates an Ed25519
deploy key in the service and answers only its public key, to add to the
repository as a read-only deploy key; `RekeyConfigSource` replaces it, and
no method accepts a private key. The URL is SSH only, to a host the service
is configured with. `GetConfigSource` answers the source and the log of its
changes with who made them, `UpdateConfigSource` and `RemoveConfigSource`
change and remove it, and `CheckConfigSource` reaches the repository with
the key and answers the branch's head commit or why it could not
(`key_refused`, `branch_missing`, and others). Every method takes
`env_admin`.

**Environment, plans:** the service polls the config source's branch and
keeps a `Plan` of its head commit: the repository's changes, each
environment's new content with the diff, validation's answer assuming the
schema set the same plan activates, the schemas it activates with their
publishers, the scopes an apply needs and a digest over the changes.
`ConfigSourceService` gains `GetPlan` (the latest stored plan, or one by
digest), `ListPlans` and `PlanBranch`, which plans any branch of the
source's repository on demand without storing it. An `EnvironmentPlan`
says when its change undoes a `Restore` (`undoes_restore_of`) or a direct
write (`undoes_direct_write`), and lists the problems in carried-over user
targets apart. `ConfigSource.last_poll` is the outcome of the latest poll,
with the reason a fetch or plan failed (`tree_invalid`, `lock_mismatch`,
`schema_unavailable`, `schema_publisher_unknown`, `hub_unavailable`,
`repository_unavailable`, `plan_failed`, or a check's reasons). New refusal
reasons: `no_config_source` and `not_planned`. Every method takes
`env_admin`; `env_read` and `env_validate` see no plan.

**Environment, applies:** `ConfigSourceService.ApplyPlan` applies the plan
of the config source's head as the person asking, naming the commit and
the plan's digest: the repository's changes with the caller's token,
forwarded to the repository, then each environment's revision as the
caller. Before executing anything the service plans the head again and
refuses `not_head`, `plan_changed` (with the new digest, and the new
`Plan` as an error detail), `plan_invalid`, `revision_pending` or
`lower_required`, and a token without the plan's scopes with
`missing_scopes`, or bound to a key with `token_bound`. One apply runs at
a time (`apply_running`). Applies are recorded as `Apply`: who, which
commit and digest, its `ApplyState`, the repository changes it executed
and the revisions it wrote, pending ones marked. A partial apply is
resumed by applying the new, smaller plan, and the records link the two
(`resumes`, `resumed_by`). `GetApply` and `ListApplies` read them. New
refusal reasons: `not_head`, `plan_changed`, `plan_invalid`,
`missing_scopes`, `token_bound`, `apply_running`, `apply_failed`,
`apply_partial` and `no_such_apply`.

## [v0.32.0] - 2026-11-26

**New service (environment):** `elephant.environment.v1` is the declaration
for elephant-environment, which holds what is true of one installation of the
newsroom client and is safe to reach a browser: identity, public service
addresses, the plugin set with pinned versions and settings, the mirror core
module, flags, unit and user targets, host settings, and the publisher
allow-list. Every change is a numbered, immutable revision; on the environment
that owns its collab instance a write is pending until the BFF reports that
the instance took its configuration. It is two services in one package:
`EnvironmentsService` for the BFF (`GetEnvironment`, a long poll on the
environment's change counter, `GetRevision` and `Report`, under `env_read`
and `env_report`) and `EnvironmentAdminService` for administrators
(`UpdateEnvironment`, `Restore`, `AbandonRevision` and `ListRevisions` under
`env_admin`, `ValidateEnvironment` and `Resolve` under `env_validate` too, and
`AddPublisher` and `RemovePublisher` under `env_trust`, and `ListPublishers`
under `env_trust` or `env_admin`). It
is declared at `elephant/environment/v1/service.proto`; Go consumers import
`github.com/ttab/elephant-api/elephant/environment/v1` and
`github.com/ttab/elephant-api/elephant/environment/v1/environmentv1connect`.

**Connect only, on connect-go's own interface:** like collab and tables, it is
in the versioned layout, so `environmentv1connect` holds only connect-go's
`New<Service>Client` and `New<Service>Handler`. There is no `/twirp/` mount
and no plain-interface adapter.

## [v0.31.0] - 2026-11-23

**New service (tables):** `elephant.tables.v1` is the declaration for
elephant-tables, which gives a document its own tabular data in a SQLite
database of the document's current generation. It is seven services in one
package: `DatabasesService` (create, describe, fork, restore in place,
history, recovery from a lost replica, delete and undelete), `SchemaService`
(namespaces, tables, columns, constraints, indexes, type changes with a
dry run and declared schemas), `DataService`
(rows, mutations, undo, read-only SQL, column summaries, agent
suggestions, presence, and the `Watch` change stream), `SnapshotsService`
(export snapshots and publications), `ImportsService` (upload, analyze,
apply), `EventsService` (the tenant's coarse event log, over the
`WatchEvents` stream) and, for operators, `AdminService` (databases out
of sync with their documents, and the deployment's data limits). It is
declared at `elephant/tables/v1/service.proto`; Go consumers import
`github.com/ttab/elephant-api/elephant/tables/v1` and
`github.com/ttab/elephant-api/elephant/tables/v1/tablesv1connect`, and the
README's service table and Connect client section describe it.

**Connect only, on connect-go's own interface:** like collab, tables is in
the versioned layout and declares streams, so `tablesv1connect` holds only
connect-go's `New<Service>Client` and `New<Service>Handler`. There is no
`/twirp/` mount and no plain-interface adapter. Both streams are server
streams and need no HTTP/2 transport.

Changes:

- Document generations: a database belongs to one generation of its
  owning document, the repository's nonce. Requests name a database by
  the document's UUID and are served from the current generation's, read
  with the caller's token, so every database-scoped call needs read
  permission on the document. `DatabaseInfo.id` (9) is the database's
  own id, `DatabaseInfo.document_nonce` (10) its generation and
  `DatabaseInfo.parent_id` (11) its parent's id; `Event.database_id` (9)
  and `Event.document_nonce` (10) name the database and the generation it
  was bound to when the event happened. `database` and `parent_database`
  fields name owning documents. `CreateDatabase` binds to the current
  generation, so a document created again under a deleted one's UUID gets
  a database of its own while the deleted generation's stays archived
  until its deletion is purged; it answers `already_exists` when the
  generation has a database, `failed_precondition` for a generation the
  service has seen deleted, `unavailable` while an earlier generation's
  database is not archived yet, and `aborted` when the generation changes
  during the call. A fork into the document whose pod died before it
  opened does not keep the document from getting a database.
- `DataService.Suggest` needs the `doc_suggest` scope together with
  `doc_read`, and read permission on the document; any caller holding the
  scope may suggest, an agent or a person. `Suggestion.agent` is the token
  subject of whoever made the suggestion.
- Database size: `DatabaseInfo.data_size` (12) is the database's size in
  bytes without its change log and free pages, measured by the serving pod
  and up to 30 seconds old; it is unset when the response does not open
  the database. `DatabaseInfo.soft_size_cap` (13) is the size past which a
  client should warn; it is reported and never enforced.
- `DatabasesService.DeleteDatabase` is served: it archives the database
  of the document's current generation while the document lives on, logs
  a `deleted` event and ends the database's `Watch` streams; a second
  call is `not_found`. The service keeps the archived database for a
  retention window before deleting it, and a document restore never
  brings it back; `UndeleteDatabase` can within the window, which logs
  `undeleted`. Its pending imports do not run while it is deleted.
  `CreateDatabase` and `Fork` then give the generation a
  new, empty database, numbered on within the generation in
  `DatabaseInfo.generation` (14), with an id of its own: a generation's
  first database has the nonce as its id, a later one an id derived from
  the nonce and the number. A `Fork` is refused with `aborted`, for a
  retry, when another database of the generation was created or deleted
  while it made its copy.
- Namespaces: every table belongs to a namespace, named by the
  application that created it, and a change batch touches exactly one.
  The `Namespace` message (name, the advisory `schema_editable` flag, and
  `schema_version` (3) and `schema_digest` (4)) and
  `SchemaService.UpdateNamespace`, which sets the flag as a change batch.
  `Table.namespace` (6), `DatabaseInfo.namespaces` (8) and
  `DescribeResponse.namespace` (4). A required `namespace` on
  `DescribeRequest` (2), `CreateTableRequest` (4), `UpdateTableRequest`
  (5), `DeleteTableRequest` (3), `AddColumnRequest` (4),
  `UpdateColumnRequest` (4), `ChangeColumnTypeRequest` (7),
  `DeleteColumnRequest` (4), `ListRequest` (8), `MutateRequest` (5),
  `UndoRequest` (3), `ChangesRequest` (4), `WatchRequest` (5),
  `SummarizeRequest` (6), `SuggestRequest` (5), `ResolveSuggestionRequest`
  (5), `ListSuggestionsRequest` (3), `AnalyzeRequest` (5) and
  `WatchEventsRequest` (2); `ImportPlan.namespace` (8),
  `Suggestion.namespace` (11), `Change.namespace` (15),
  `Change.namespace_state` (16), `ImportJob.namespace` (10) and
  `Event.namespace` (8). `ChangesResponse.cursor` (3) is how far a read
  reached, past the other namespaces' changes. `RestoreResponse.batches`
  (8, `NamespaceBatch`) lists the batches of a restore, one per namespace
  it changes. A table's view for `Query` is named
  `<namespace>__<key>`.
- Stable keys: `Table.key` (7), unique within the namespace, and
  `Column.key` (8), unique within the table, given at creation or made by
  the service from the name, and never changed. `CreateTableRequest.key`
  (5) and `ImportCandidate.table_key` (13) give a new table's key, and a
  new column's comes from its `Column.key`. Requests that take a namespace
  accept a key wherever they name a table or column by id; ids always
  start with a digit and keys with a letter. A deleted table's or column's
  key stays reserved while the change log holds the deletion, and a key in
  use or reserved is refused with `already_exists`. Keys name the views
  `Query` reads and their columns, so a rename changes nothing a
  statement names; a table or column key may not start with `sqlite`,
  `pragma`, or `t_`/`c_` and an id, a table key may not be an SQLite
  table-valued function's name and a column key may not be `id`, each
  refused with `invalid_argument`. SQL keywords are allowed as keys and
  are quoted in SQL. The display name of a table or column is free
  text.
  `UpdateColumnRequest.column` is matched on its key when its id is empty.
- Constraints: `Column.required` (9), and unique constraints and indexes
  as the `Index` message in `Table.indexes` (8), at most 16 per table and
  8 columns each, set with `SchemaService.SetRequired`, `AddIndex` and
  `DeleteIndex`, each a change batch; the first two take a `dry_run`. A
  write that would leave a required column empty or duplicate a unique
  constraint's values is refused per operation with a
  `ConstraintViolation`, in `MutationResult.violation` (6); adding a
  constraint existing rows break is `failed_precondition` with a
  `ConstraintViolations` detail. `UpdateColumn` ignores `required`; a
  column an index covers cannot be deleted, nor retyped when a unique
  constraint covers it. In `ChangeColumnType` and the constraints, a cell
  that would convert to an empty value counts as not converting.
- Declared schemas: `SchemaService.EnsureSchema` (`EnsureSchemaRequest`,
  `EnsureSchemaResponse`) declares the whole schema of a namespace with a
  version, as `SchemaDeclaration`, `DeclaredTable`, `DeclaredColumn` and
  `DeclaredIndex`, matched by key, and applies the difference as one
  change batch. A dry run returns the planned `SchemaStep`s
  (`SchemaStepKind`) and the rows that would refuse them. An older
  version, or the stored one with another schema, is
  `failed_precondition` with the reason `schema_version_conflict` and a
  `SchemaVersionConflict` detail; the digest does not depend on the order
  of tables and of indexes. A declaration batch undoes as a whole or not
  at all, and a declaration may take a key only a deletion reserves.
  `ConstraintViolation` also reports a cell that does not convert to a
  declared type.
- Rounding to number: `ChangeColumnTypeResponse.rounded` (4) and, for a
  type change step of a declaration, `SchemaStep.rounded` (6) count the
  cells whose integer or decimal value a conversion to
  `COLUMN_TYPE_NUMBER` rounded, on a dry run too. Such a cell still
  converts; `COLUMN_TYPE_NUMBER` is documented as a double that holds
  integers exactly only up to 2^53 and decimals to about 15 significant
  digits.
- `QueryRequest.namespace` (5), optional, scopes a `Query` statement to
  one namespace: it sees that namespace's views under their tables' keys
  alone and only that namespace's rows of `_tables` and `_columns`.
  Without it a statement sees every namespace under `<namespace>__<key>`.
- `QueryRequest.named_params` (6), a map of values keyed by parameter
  name without its prefix, binds a statement's named parameters:
  `:name`, `@name` and `$name` all bind the entry for `name`. A statement
  takes `params` or `named_params`, not both. A name is
  `[A-Za-z_][A-Za-z0-9_]*`; the TCL forms `$name(...)` and `::` names,
  and `#name`, are refused. A parameter without a value, and a value no
  parameter uses, positional or named, are `invalid_argument`. Both kinds count
  together against the parameter cap.
- `RestoreRequest.namespace` (5), optional, limits a restore to one
  namespace: its tables, rows, schema, constraints, declared schema
  version and `schema_editable` flag go back to the point as one restore
  batch in that namespace, and `tables` may name tables by key, refusing
  a key that named one table now and another at the point as ambiguous. A
  restore of the whole database or of a whole namespace also puts back
  each namespace's `schema_editable` flag. A restored table whose key a
  table outside the restore holds is refused with `already_exists`.
  `PointInTime.snapshot` refuses a publish
  snapshot with `invalid_argument`.
- `Watch`: `Heartbeat.resume` (3) is the cursor a stream may be resumed
  from; it moves past other namespaces' changes, so a client of a quiet
  namespace keeps a cursor the change log still holds.
  `WatchRequest.tables` follows a key: a table created under it while the
  stream runs matches from its `table_create` on.
  `WatchResponse.suggestion` brings a suggestion too large for the stream
  as a notice without its mutations or rationale, read whole with
  `ListSuggestions`.
- Snapshots: `Snapshot.txid` is a replica position, in the cursor's
  epoch, that holds the snapshot's state; every snapshot is synced to the
  replica before it is recorded, and taking one again at the same cursor
  renews its expiry, unless it has expired. `Snapshot.expires` applies to
  restore points as well as exports. `GetSnapshot` and `GetPublication`
  answer an id that names nothing exactly as one the caller may not read.
- `DatabasesService.Fork` syncs the source after the state is copied,
  until its replica holds the fork point; a fork whose pod died before it
  opened refuses opens with `unavailable` until it is removed a few
  minutes later.
- Recovery: a database whose newest replica has nothing restorable
  refuses to open with `failed_precondition` and the reason
  `recovery_needed`. `GetDatabaseResponse.recovery` (`DatabaseRecovery`)
  reports the lost epochs, when the lost version was last saved, the
  epoch and TXID offered instead with the time of its newest restorable
  version, and the epoch the offer cuts short when only the end of the
  newest replica is missing, without opening the database.
  `DatabasesService.RecoverDatabase` accepts the offer, with `doc_write`
  and the caller's token, and logs a `recovered` event; cursors from the
  skipped epochs are invalid afterwards. The request echoes the whole
  offer and is refused with `failed_precondition` when any part of it no
  longer matches.
- `DataService.Summarize` returns the distribution of one column for a
  table widget at card size: a count per value for a choice or boolean
  column, a histogram for an integer, number, decimal, date or datetime
  column (decimal values treated as numbers), plus empty and other
  counts. `Table.summary_column` names the column summarised by default,
  and `UpdateTableRequest.summary_column` sets it; an empty
  `UpdateTableRequest.name` leaves the name unchanged.
- `DataService.Suggest`: only the cell writes of a `RowUpdate` need
  `expected`, not those of a `RowInsert`; a suggested delete or move
  conflicts when its row changed after the suggestion was made, reported
  as a `CellConflict` with an empty `column`; the open suggestions of a
  database are limited in number, per token subject and in bytes, refused with
  `resource_exhausted` past a limit; and document references in the
  operations are stored with their UUID alone.
- `DocumentRef.unresolved` (4) marks a reference the service did not look
  up, because the response references more distinct documents than one
  response resolves, or because the lookup failed after the request's
  write had committed; its title is empty and `no_access` is false. A
  write's response is never failed because of its references.
- Imports: `CreateUploadRequest.size` (4) is required, the file's size in
  bytes, which the presigned URL signs as the PUT's Content-Length; a
  size past the file size limit, or more pending uploads to a database
  than a caller may hold, is refused with `resource_exhausted`.
  `ImportJob.error` (9) says why a job failed. `ImportCandidate.header_row`
  counts from 1, as a spreadsheet numbers its rows, and 0 means no header
  row. `ImportCandidate.delete_missing` deletes the missing rows before
  the source is written. An import the service does not do yet, from
  another database or as a round trip, is refused with `unimplemented`
  by `Analyze` and `Apply` alike. `Analyze` refuses an uploaded SQLite
  database with `unimplemented` too, while `Apply`, which does not read
  the file, accepts its plan and the job fails with that message; a file
  it does not accept, such as a legacy `.xls` workbook, is
  `invalid_argument`.
- Events: `EventsService.WatchEvents` carries only the events of
  documents the caller may read, so ids need not be consecutive on one
  stream, and checks a database from its first event of any namespace. It
  opens with a heartbeat, a `WatchEventsResponse` without an event, and
  sends one every 30 seconds without events, also while it passes over
  withheld events; it ends with `lease_moved` when the pod shuts down and
  with `cursor_invalid` when resumed past the newest event or past the
  retention. `WatchEventsResponse.position` (2) is the id of the last
  event the stream has passed, sent or withheld, which a client resumes
  from. `Event.type` includes `undeleted`, a database live again once its
  deleted generation is restored. `deleted` and `undeleted` are sent to a
  caller whose token was found to read the document before it was
  deleted, on the same stream since the document's ACL last changed or
  in the service's short-lived access cache, and otherwise when the
  document exists and is readable: after `DeleteDatabase`, or once
  restored. A token
  with the `eventlog_read` scope gets every event unfiltered, without
  `doc_read`.
- Out of sync: `AdminService`, for operators, needs the `tables_admin`
  scope. A repository event the service skipped after it failed to
  apply, a document's deletion or restore, leaves the document's
  database out of sync with the document, and the document's later
  deletions and restores are held back behind it;
  `ListOutOfSync` lists the skipped and held-back events
  (`SkippedEvent`), a page at a time, and `Reconcile` reads the document
  from the repository, applies what each would have done in event order,
  binds the current generation's database when the repository reports
  it restored, and clears them (`ReconciledEvent`). Until
  then every call naming the database, and `CreateDatabase` and `Fork`
  into the document, are refused with `failed_precondition` and the
  reason `out_of_sync`.
- Data limits: `AdminService.GetLimits` returns the deployment's data
  limits (`DataLimit`), each with its value in effect, its built-in
  default, whether an operator overrides it, and the range accepted;
  `UpdateLimits` sets some and resets others in one change, refusing an
  unknown name, a value out of range or values that contradict each
  other with `invalid_argument`. Both need `tables_admin`. The limit
  numbers the comments give are now the defaults.
- Undelete: `DatabasesService.UndeleteDatabase` brings back a database
  a caller deleted, within its retention, as it was when deleted, and
  logs `undeleted`. It takes the document's UUID in `database` and, to
  pick an earlier one, the database's number in the current generation
  in `generation`; unset brings back the most recently deleted.
  `UndeleteDatabaseResponse.info` describes the database without opening
  it. It needs what `DeleteDatabase` needs, and is refused with
  `failed_precondition` and the reason `not_deleted`,
  `deleted_with_document`, `generation_ended`, `newer_database`,
  `purging` or `purged` when it cannot.
- Query of a publish snapshot: `QueryRequest.snapshot` (7), optional,
  runs the statement against a publish snapshot of the database instead
  of its live tables, so that a system processing a published document
  reads the data as it was published. `database` stays required, and the
  snapshot must be one of the current generation's database: any other
  id is `not_found`, as `GetSnapshot` answers it, and an export or a
  restore point is `invalid_argument`. Access, views, namespace scoping,
  caps and the rate limit are a live query's, and the response's `cursor`
  is the snapshot's.
- New RPC `Documents.BulkGetAssignmentInfo`, which takes up to 200
  assignment UUIDs and returns, for each one found, the planning item it
  currently belongs to, that planning item's event and the assignment's
  deliverables. It answers what `BulkGetDeliverableInfo` answers for a
  deliverable, from the assignment's own UUID, so a client following an
  assignment that is moved between planning items needn't carry the
  planning item along. An assignment the
  client may not read through its planning item is left out like one that
  does not exist. New messages `BulkGetAssignmentInfoRequest`,
  `BulkGetAssignmentInfoResponse` and `AssignmentInfo`.
- Requires `connectrpc.com/connect` v1.21.1, up from v1.20.0, so consumers
  move to it with this release. The generators are unchanged: `ttab/mage`
  v0.17.0 pins the same ones as v0.15.0.

## [v0.30.0] - 2026-11-18

**Breaking (Comments):** `Comments.WaitForComments`, the interim wakeup poll
for comment changes, is removed together with `WaitForCommentsRequest` and
`WaitForCommentsResponse`. Nothing called it. The `Stream` of the new
`NotificationsService` replaces it.

Changes:

- New service `elephant.user.v1.NotificationsService`, the notification feed:
  `Stream` is a server stream of the caller's rows, replayed and then live,
  `ListNotifications` lists them, `Subscribe`, `Unsubscribe` and
  `ListSubscriptions` manage which documents a user hears about, and `Ingest`
  is where producers record an event about a document. `Ingest` needs the
  new `user_notify` scope, every other RPC the `user` scope.
- The service is Connect only, in the versioned layout like collab: messages
  in `github.com/ttab/elephant-api/elephant/user/v1` and connect-go's
  `NewNotificationsServiceClient` and `NewNotificationsServiceHandler` in
  `userv1connect`. There is no Twirp path.
- The `kind` comments on `CommentThread` and `CreateCommentRequest` no longer
  state a 128 byte limit, since the service no longer enforces one. The
  pattern is unchanged.

## [v0.29.5] - 2026-11-18

Changes:

- New RPC `Documents.BulkCheckPermissions`, which takes up to 200 document
  UUIDs and a permission and returns the UUIDs the caller holds that
  permission on, answered for the caller's own subject and units. A UUID
  with no document is left out like one the caller may not use, and
  elevated scopes grant the permission as they do in `GetPermissions`. New
  messages `BulkCheckPermissionsRequest` and `BulkCheckPermissionsResponse`.
- `EventlogItem` and `DocumentMeta` gain `restored_from_nonce` and
  `restored_from_delete_record_id`, naming the deleted generation and the
  delete record a restored document was restored from. On the eventlog they
  are set on every event a restore emits, `restore_finished` included;
  `delete_record_id` stays reserved for delete events. Both are empty for
  documents that weren't created by a restore.
- New packages `elephant.stream.v1` and `elephant.delegate.v1`, the APIs of
  elephant-stream and elephant-delegate, moved here from those repositories
  unchanged on the wire. The Go packages are now
  `github.com/ttab/elephant-api/elephant/stream/v1` (`streamv1`) and
  `github.com/ttab/elephant-api/elephant/delegate/v1` (`delegatev1`), with
  Connect clients and handlers in `streamv1connect` and `delegatev1connect`.

## [v0.29.4] - 2026-11-16

Changes:

- The `kind` of a comment thread, on `CommentThread` and
  `CreateCommentRequest`, is documented as reverse domain notation, such as
  `se.ecms.user.comments.factcheck`: lowercase labels that start with a
  letter, at least three joined by dots, at most 128 bytes. The service
  refuses any other non-empty kind with `invalid_argument`. Field names and
  numbers are unchanged.

## [v0.29.3] - 2026-11-16

**New messages (collab lifecycle events):** a `Collaborate` stream can watch
session and presence events for a set of documents without a Yjs
subscription to each. `CollaborateRequest` gains `watch` and `unwatch`, and
`CollaborateResponse` gains `lifecycle` and `watching`; all four are
connection-scoped and leave `doc` empty. The service sends the current state
of each watched document as ordinary events, then `watching`, then events as
they happen. There is no new RPC. Nothing serves these yet.

**Documented (subscription keys):** `CollaborateRequest.doc` is a
subscription key, `uuid | mode ":" uuid`: `o:<uuid>` is an observer's
subscription and `e<N>:<uuid>` one editor's per key. A bare UUID behaves as
before, so existing clients are unaffected.

Changes:

- New enum `LifecycleEventKind` (`SESSION_STARTED`, `SESSION_ENDED`,
  `PRESENCE`), and new messages `Watch`, `Unwatch`, `Watching`,
  `LifecycleEvent`, `SessionStarted`, `SessionEnded`, `PresenceJoined`,
  `PresenceLeft` and `WatchRefused`.

## [v0.29.2] - 2026-11-15

**New enum value (spell entities):** `CorrectionLevel` gains `LEVEL_ENTITY`,
for text that matches a known entity in the repository. Nothing produces it
yet; once spell does, `Check.Text` reports recognised entity names, correctly
spelled ones included, at that level. A client that renders every correction
as an error has to handle `LEVEL_ENTITY` as an "is this?" prompt instead.

Changes:

- `Suggestion` gains `uuid` and `type`, the entity document a suggestion
  refers to when it is an entity candidate, with `type` as the raw document
  type such as `core/person`. Both are empty for other suggestions. The
  `description` comment now says that for an entity candidate it is what tells
  two entities of the same name apart.
- `TextRequest` gains `accepted`, the words and phrases the caller has already
  accepted, which are then not reported and suppress shorter overlapping
  corrections. `SuggestionsRequest` deliberately has no equivalent: a client
  should not ask for suggestions on a span it has accepted.

## [v0.29.1] - 2026-11-13

Changes:

- New RPC `Documents.ListDocuments`, a keyset-paginated listing of the
  documents of a type, optionally narrowed to the documents whose head for a
  status points at a version, or to those at a workflow checkpoint. It
  returns the selected or the current version of each document, as the whole
  document or a subset, optionally with its meta, and is meant for building
  derived state from a whole set of documents before tailing the eventlog.
  New messages `ListDocumentsRequest`, `ListDocumentsSelector`,
  `ListDocumentsResponse` and `ListDocumentsItem`, and the enum
  `ListVersion`.

## [v0.29.0] - 2026-11-12

Changes:

- New service `elephant.user.Comments`, for threads of comments on repository
  documents: `CreateComment`, `UpdateComment` and `DeleteComment` write
  comments, `GetThread` and `ListThreads` read threads with their comments,
  `ResolveThread` and `ReopenThread` change a thread's state, `ListMentions`
  lists the comments that mention the caller, and `WaitForComments` is an
  interim wakeup poll for comment changes on a set of documents, to be
  replaced by a comment stream. Every RPC needs the `user` scope; the rest of
  access follows the caller's read or write permission on the document.
- Go consumers get `user.Comments` and, in `user/userconnect`,
  `NewCommentsServiceClient` and `NewCommentsServiceHandler`, alongside the
  Twirp `NewCommentsProtobufClient` and `NewCommentsJSONClient`.
- `SchemaUsage` gains `SCHEMA_USAGE_COMMENTS`, the usage the comment body
  schema is registered under through the `Configuration` service.

## [v0.28.3] - 2026-10-23

**Changed messages (mirror module owners):** a mirror module now declares an
application's block owners as a chain of the application's list fields, as
`["assignments"]`, rather than by block type, since a block type is reused
across the platform and only the path to a block decides whether it is an
application's owner. `DescribeMirror` reports each application's owners in
that shape and the document types it edits, and `RenderField` reports the
path from the document root to each block owner it renders, which is what
addresses the block in the document.

Changes:

- `MirrorOwnerSpec` loses `block_type` (field 2, now reserved) and gains
  `field_chain`, the list fields from the root down whose items are the
  owners. This removes a field from a released message, which nothing
  in production reads: Go code reading `BlockType` no longer compiles.
- `MirrorApp` gains `doc_types`.
- `MirrorOwner` gains `path`, one `MirrorPathStep` per block from the
  top-level block down.
- New message `MirrorPathStep`: the array a block sits in (`kind`) and its
  non-empty block attributes.

## [v0.28.2] - 2026-10-15

**New RPCs (mirror modules):** an editor application's reflect, compiled to a
WebAssembly module, is registered with the collab service under the
application ids it declares, and the service runs it to copy staging under
`_collab` into the NewsDoc tree. `RegisterMirror` stores a module from its
bytes, version and digest and never goes backwards per application id (a
rebuild of the same version under a new digest replaces it);
it requires the new `collab_mirror` scope rather than `collab_admin`, which
would also grant document access. `GetMirror` returns the registered module
(`collab_mirror` or `collab_admin`), and `DescribeMirror` what it declares —
applications with their owners, field maps and the application each stages
under, seeders, html-carrying data keys and marks (`doc_read` or
`doc_admin`). For peers that edit staging without a browser,
`RenderField` renders a staged field of the live document per owner
(repository `r` on the document), and `StageBlocks` returns the staging delta
for new blocks (`doc_read` or `doc_admin`). html-carrying data values travel as trees of
`TreeNode`s, or as html in the platform's subset where a request asks for it.

Changes:

- `elephant.collab.v1.CollaborationService` gains `RegisterMirror`,
  `GetMirror`, `DescribeMirror`, `RenderField` and `StageBlocks`, with their
  request and response messages.
- New messages `MirrorVersion`, `MirrorApp`, `MirrorOwnerSpec`,
  `MirrorSeeder`, `MirrorHtmlKey`, `MirrorMark`, `RenderedOwner`,
  `MirrorOwner`, `MirrorBlock`, `MirrorDataValue`, `Tree`, `TreeNode`,
  `DeltaOp` and `XmlTextView`, and the enum `MirrorRegistrationOutcome`.
- `elephant/collab/v1/service.proto` imports
  `google/protobuf/struct.proto`.
- `Subscribe` gains `app_ids`, the application ids the client stages
  under, so the service can tell a client on a superseded major.

## [v0.28.1] - 2026-10-12

**New fields and RPC (tags and metadata on sketches):** a sketch carries
`tags`, a list of strings that classify it, and `metadata`, a flat string
map of application facts about it, both stored outside the document.
`CreateSketchRequest` takes them, `SketchSummary` returns them, and
`ListSketchesRequest.tags` filters the listing to sketches carrying every
listed tag. `UpdateSketchMetadata` replaces both in full, the
`UpdateSketchACL` contract, and requires `w` on the sketch's ACL. Limits:
tags non-empty and at most 64 bytes, at most 32 per sketch; keys at most
64 bytes, values at most 1024 bytes, at most 32 entries. The service does
not interpret tag syntax.

**New RPC (read a sketch without subscribing):**
`elephant.collab.v1.CollaborationService.GetSketch` returns a sketch's
`SketchSummary` and its last saved content as a NewsDoc, the sketch analogue of
reading a repository document. Until now the only way to read a sketch's
content was to subscribe to it. The document is the last materialised copy of
the collaborative state: exact for a sketch with no open session, and up to
the auto-snapshot interval behind while one is being edited, so it is not a
substitute for subscribing. It requires `r` or `w` on the sketch's ACL, or the
`collab_admin` scope.

Changes:

- `elephant.collab.v1.CollaborationService` gains `GetSketch`, with the new
  `GetSketchRequest` (`doc_id`) and `GetSketchResponse` (`sketch`,
  `document`) messages.
- `elephant.collab.v1.CollaborationService` gains `UpdateSketchMetadata`,
  with the new `UpdateSketchMetadataRequest` (`doc_id`, `tags`, `metadata`)
  and `UpdateSketchMetadataResponse` messages.
- `CreateSketchRequest` gains `tags` and `metadata`; `SketchSummary` gains
  `tags` and `metadata`; `ListSketchesRequest` gains `tags`.

## [v0.28.0] - 2026-10-06

**New fields (inbox broadcast):** `elephant.user` gains three additive fields
for the inbox redesign in elephant-user, where messages become addressable to
a unit or an org and one id order spans everything a caller can read.
`PushInboxMessageResponse` gains `id`, the id of the stored message, or of the
message previously stored for the same recipient and payload uuid, since a
repeated push is answered with the existing message rather than a duplicate.
`PollInboxMessagesRequest` and `PollEventLogRequest` gain `size`, the maximum
number of items to return, defaulting to 10 and treated as 100 above that; the
same ceiling now applies to `ListInboxMessagesRequest.size`. No field is
renamed or renumbered, so a generated client built against v0.26.0 keeps
working; what changes on the wire is decided by the elephant-user release that
implements it, not by this declaration.

The comments on the inbox RPCs and messages describe the new semantics: a
recipient may be a user sub, `core://unit/<id>` or `core://org/<id>`; a poll or
list spans the caller's sub, org and units; `is_read`, `updated` and delete are
per caller, and a delete hides the message for the caller only.

Changes:

- `elephant.user.PushInboxMessageResponse` gains `id` (1).
- `elephant.user.PollInboxMessagesRequest` gains `size` (2).
- `elephant.user.PollEventLogRequest` gains `size` (2).

## [v0.27.0] - 2026-10-05

**New messages and fields (sync handshake and lineage on `Collaborate`):**
the stream now carries both halves of the y-protocols sync handshake, so a
client can push edits the server lacks, such as ones made offline. A subscribe
is answered with `sync_step2`, then the new `CollaborateResponse.sync_step1`
carrying the server's state vector (read-write subscriptions only), then
`synced`; the client answers `sync_step1` with the new
`CollaborateRequest.sync_step2`, which may be up to 1 MiB rather than an
update's 32 KiB. `Subscribe.lineage` declares which CRDT lineage the client's
local document belongs to, and `Synced` reports the session's `lineage` and
`state_vector`. The comments on `CollaborateResponse` and
`CollaborateRequest.sync_step2` carry the full contract.

**Behaviour change (subscribe answers):** once elephant-collab implements this
contract, existing clients see two differences without opting in. A subscribe
whose state vector belongs to a different lineage than the session's, such as
a reconnect with a local document from a session since evicted and re-seeded,
is refused with the new `Close` reason `lineage_mismatch` and gets neither
`sync_step2` nor `synced`, even when it declares no lineage. Until now such a
client's updates referenced items the new seed does not hold, so the server
parked them as pending and never integrated them; with the client's
`sync_step2` carrying its whole old history, merging would duplicate the
document's structure instead, which is what the refusal prevents. The `Close`
message is a JSON object in the shape of `session_terminated`'s,
`{"lineage": "...", "reason": "...", "version": 12}`: the session's current
lineage, why the client's lineage ended (`frozen`, `reset`, `purged`,
`discarded`, `promoted`, `expired`, `anchor_moved` or `unknown`), and the
repository version it ended at; `CollaborateResponse.close` describes each
reason. A client should treat that as the end
of the subscription and keep its local document rather than resubscribe with
it. A repeat `subscribe` on an open subscription, which got only `synced`, now
gets `sync_step1` first; a client with nothing to send may ignore it.

Changes:

- `elephant.collab.v1.CollaborateResponse` gains `sync_step1` (9), a new
  `SyncStep1` message carrying `state_vector`, sent between `sync_step2` and
  `synced`; the response documents the handshake order, including what a
  repeat subscribe gets.
- `elephant.collab.v1.CollaborateRequest` gains `sync_step2` (8), reusing
  `SyncStep2`, for the client's answer to the server's Step 1, with its own
  1 MiB payload cap.
- `elephant.collab.v1.Subscribe` gains `lineage` (5), and `Synced` gains
  `lineage` (2) and `state_vector` (3).
- `CollaborateResponse.close` documents the `lineage_mismatch` reason and its
  JSON message, and `Subscribe.state_vector` the rule the lineage guard applies
  to it.
- `elephant.collab.v1.CollaborativeSession` gains `lineage` (15), the
  lineage the session was seeded with or, when it resumed the state of an
  evicted session, continued; `GetCollaborativeSession`,
  `ListCollaborativeSessions` and `ListActiveCollaborativeSessions` all
  report it.

## [v0.26.0] - 2026-09-18

**New service (collaborative editing):** `elephant.collab.v1` is the
declaration for elephant-collab, which until now kept it in its own
repository. It carries the synchronous control plane — `Snapshot`,
`BeginPublish` and `CancelPublish`, the inspection, session and sketch RPCs,
`BulkSnapshot` and `GetDocumentTimeline` — and `Collaborate`, a bidirectional
stream that is the server-side counterpart of the WebSocket the service
terminates for browsers. Go consumers import
`github.com/ttab/elephant-api/elephant/collab/v1` and
`github.com/ttab/elephant-api/elephant/collab/v1/collabv1connect`.

**Connect only, on connect-go's own interface:** collab is the first service
here that generates neither Twirp nor the plain protobuf service interface. A
bidirectional stream has no room in an interface that returns a single
response, so `collabv1connect` holds connect-go's own
`NewCollaborationServiceClient` and `NewCollaborationServiceHandler`, which
speak `*connect.Request[T]` and `*connect.Response[T]`. There is no `/twirp/`
mount for it and no plain-interface adapter alongside them. The
`Collaborate` stream needs an HTTP/2 transport; the unary RPCs on the same
service do not.

**New layout (versioned directories):** it is also the first declaration in
the versioned layout, at `elephant/collab/v1/`, which is what buf's
directory-match rule requires for the `elephant.collab.v1` package and what
`mage rpc:stub` scaffolds for anything new. The shape follows the layout, so
nothing in the magefile configures it, and none of the existing services
moved or changed.

Changes:

- `elephant.collab.v1` is declared at `elephant/collab/v1/service.proto`, with
  the messages generated into `elephant/collab/v1` and connect-go's client and
  handler into `elephant/collab/v1/collabv1connect`.
- The README's service table, Connect client section and generation notes
  describe the Connect-only shape and the versioned layout.

## [v0.25.2] - 2026-09-17

**New field (a hit says what it is):** `elephant.index.HitV1` gains
`document_type`, the type of the document the hit is for. A query that spans
several document types returns a mixed result set, and until now nothing on
the hit told them apart — `HitV1` carried the id, the score, the fields, the
source, the sort values and the document, and none of them name the type. A
caller that needed it had to infer it from a field it had indexed itself, or
run one query per type so that the type was known from the query rather than
the answer. Existing fields are untouched and a caller that ignores the new
one is unaffected.

Changes:

- `elephant.index.HitV1` gains the `document_type` field (7).

## [v0.25.1] - 2026-09-17

**New field (multi-type index queries):** `elephant.index.QueryRequestV1` gains
`document_types`, a repeated string, alongside the singular `document_type`.
It names the document types a query should span, and an empty list still means
every type. The two fields are additive rather than exclusive: a request that
sets both is asking for the union of them, so a caller can add the plural field
without first removing the singular one. Nothing about `document_type` changed,
and a request that never sets `document_types` behaves exactly as it did.

Two limits are the index service's, not the declaration's, and are worth
knowing before reaching for the field. Subscriptions are single-type — a
subscribing query still names exactly one — and the types are indexed
separately, so a field name that carries different types in different document
types cannot be queried or sorted on across them. `GetMappingsRequestV1` is
still single-type, so reconciling the mappings of several types is the caller's
job.

Changes:

- `elephant.index.QueryRequestV1` gains the repeated `document_types` field
  (13), for queries that span several document types.

## [v0.25.0] - 2026-09-08

**Build:** the `go` directive moves from 1.25.7 to 1.27.1, so every module that
imports this one needs a `go` directive of at least 1.27 and a toolchain that
can build it. That is the whole fleet, and it reaches further than the Connect
work does: a consumer that only wants the message types has to move its floor
too, and CI that pins a Go version rather than reading `go.mod` has to be
updated before the bump lands. `google.golang.org/protobuf` moves to v1.36.12,
which is the runtime version the pinned `protoc-gen-go` names in the generated
headers.

**New protocol (Connect):** every service now ships Connect clients and
handlers alongside the Twirp ones, in a `<package>connect` subpackage —
`repository/repositoryconnect`, `index/indexconnect`, `spell/spellconnect`,
`user/userconnect` and `replicant/replicantconnect`.
`New<Service>ServiceClient(httpClient, baseURL)` returns the same plain service
interface `New<Service>ProtobufClient` returns, so switching a Go client is one
constructor call and nothing downstream changes;
`New<Service>ServiceHandler(svc, opts...)` takes an implementation of that
interface and returns the mount path and the handler. connect-go's own
`New<Service>Client` and `New<Service>Handler`, which speak in
`*connect.Request[T]`, are generated too — the `Service` infix is what tells the
two apart. Nothing about the Twirp clients, the Twirp server interfaces or the
`/twirp/` paths changed, and `elephant.repositorysocket` declares no service so
it has no `…connect` package.

The Connect paths are the standard `/<package>.<Service>/<Method>`, with no
prefix: `POST /elephant.repository.Documents/Get` against
`POST /twirp/elephant.repository.Documents/Get`. They do not overlap, so both
protocols are served by one server. An ingress rule that routes on `/twirp/`
needs a sibling rule before a service can serve Connect. This module only
declares the API — whether an environment answers on the Connect paths is
decided by each service's own release.

A Connect mount answers gRPC and gRPC-Web on those same paths too, selected by
content type, but only from inside the cluster: the platform's ingress speaks
HTTP/1.1 to its targets, so neither protocol is externally reachable and
neither is offered to customers. They are a supported way for one service to
call another in the cluster. gRPC-Web is in particular not a browser protocol
here — a browser client uses Connect.

**Behaviour change (Connect JSON field names):** a Connect JSON response spells
its fields in lowerCamelCase (`{"documentUuid": "…"}`) where a Twirp response
spells them the way the `.proto` declares them (`{"document_uuid": "…"}`).
Twirp marshals with `protojson` and `UseProtoNames: true`; Connect's codec is
`protojson` with its default options, and the services deliberately do not
install a codec that makes Connect look like Twirp, since every Connect runtime
and proxy assumes the standard encoding. Nothing else about the encoding
differs — both omit unpopulated fields, both render an enum as its name and a
`google.protobuf.Timestamp` as an RFC 3339 string — and requests are
unaffected, because `protojson` unmarshalling accepts both spellings on both
stacks. This reaches a caller that reads JSON responses by hand, with `fetch`
or `curl`: change the path prefix without changing the field names and every
multi-word field reads `undefined`. The generated clients — Go, `@protobuf-ts`,
`connect-es` — parse into the generated types and see no difference at all.

**Behaviour change (Connect error bodies):** a Connect error body is
`{"code":…,"message":…,"details":[…]}` where Twirp's is
`{"code":…,"msg":…,"meta":{…}}`. Connect has no free-form meta map, so the
key/value metadata — `lock_holder_sub`, `required_any_of_scopes`, `argument`
and the rest — travels as an `elephantine.rpc.ErrorMeta` error detail, which Go
callers read with `rpc.Meta(err)` from `elephantine/rpc` and other clients read
with `findDetails`. The codes and the messages are identical on both stacks.
The HTTP status is identical except for three codes: `canceled` is 499 rather
than 408, `deadline_exceeded` is 504 rather than 408, and `failed_precondition`
— which document locks and workflow rules return — is **400** where Twirp sends
412. Anything keyed on 412 for a lock conflict has to read the code from the
body instead.

**Build change (generation):** the artifacts are generated with buf and
plugins pinned in `ttab/mage`, not with protoc in the `elephant-twirptools`
Docker image, so regenerating needs no Docker and installs nothing. The mage
targets are renamed to match: `mage rpc:generate` and `mage rpc:stub`,
replacing the `twirp:` ones. `mage newsdoc` keeps its name
and now regenerates every service afterwards, since a changed NewsDoc message
changes the descriptors the services embed. `protoc-gen-elephant-rpc`, which
writes the adapters, is pinned by `ttab/mage` like the other generators, and
`ttab/mage` also pins the Go toolchain it runs every generator under, so the
committed output no longer depends on which Go version the machine that
regenerated it happened to have. Generation needs network access: buf and the
plugins are resolved as `go run <module>@<version>`, which queries the module
proxy on every run even with a warm cache.

**Removed (OpenAPI):** the OpenAPI 3 specifications under `docs/` are gone.
They described the Twirp paths and Twirp's error schema only, nobody generated
a client from them, and the generator that wrote them cannot run under buf. The
`.proto` files are the declaration a non-Go consumer generates from. With
nothing left to stamp a version into, a release is a plain git tag: there is no
`rpc:release` target and no "bump to vX.Y.Z" commit any more.

Changes:

- The module requires `connectrpc.com/connect` v1.20.0, and that is the only
  new dependency the generated code brings with it. It still does not depend on
  `elephantine`: the generated code imports connect, the standard library and
  the message packages, and the error helpers, header propagation and
  interceptors live in `elephantine/rpc`.
- The Go code is generated by protoc-gen-go v1.36.12 where the image pinned
  v1.36.2, which rewrites every `.pb.go`: the embedded descriptor becomes a
  string constant rather than a byte slice, `unsafe` is imported, and the header
  records `protoc (unknown)` because buf reports no protoc version. The
  `service.twirp.go` files change only in the gzip encoding of their descriptor
  blob. The compiled descriptors themselves are byte-identical to the ones the
  image produced, so no message, field or method changed.
- Each `<package>connect` package has a test that asserts the adapters still
  satisfy the plain service interfaces and still mount on the unprefixed paths,
  so a regeneration that loses them fails rather than compiling.
