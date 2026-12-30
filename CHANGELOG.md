## 0.26.9

BUG FIXES:

* **A location whose address changes no longer keeps the map point of the old place.** `latitude` and
  `longitude` left out of the configuration were always planned as the values in state, so moving a
  birth from one village to another sent the new name with the old coordinates. They are now kept only
  while the address (`city`, `county`, `state`, `country`, `place_name`, `street_address1` to `3`)
  stays the same. Once any of it changes, the update sends 0 in place of the old point, as a create
  does, and the location is left without one. Correcting only the county or the state drops the
  point too, one moved by hand on Geni included, and so does an apply that returns an address edited
  on Geni to the configured one. The plan shows it as `latitude -> (known after apply)`; to keep a
  point, configure both `latitude` and `longitude`. This covers every event, `current_residence` and a
  document's `location`. A plan that changes no address is the same as before, and a point that is
  already wrong stays until it is corrected on Geni or configured. (#180)

DEPENDENCIES:

* `golang.org/x/net` v0.63.0 → v0.65.0, `golang.org/x/crypto` v0.59.0 → v0.61.0, `golang.org/x/text`
  v0.44.0 → v0.45.0 and `golang.org/x/sys` v0.50.0 → v0.51.0, with the test library
  `github.com/onsi/gomega` v1.45.0 → v1.47.1. (#179)

## 0.26.8

BUG FIXES:

* `geni_union`: the "at least two profiles" check no longer fails at plan time when
  `partners`, `children`, `foster_children` or `adopted_children` is unknown, for example when the
  members are profiles created under `for_each` in the same plan. The check runs once every member
  set is known, so a union with too few profiles is then rejected during apply rather than at
  plan. "Too Many Partners" is still checked for a known `partners`. (#176)

## 0.26.7

SECURITY:

* `golang.org/x/net` v0.59.0 → v0.63.0. govulncheck reports 0.26.6 as reachable by
  GO-2026-6603, GO-2026-6610, GO-2026-6611, GO-2026-6612 and GO-2026-6617. GO-2026-6860 and
  GO-2026-6866 are in the same module but never called.
* `golang.org/x/crypto` v0.57.0 → v0.59.0 (GO-2026-6354, GO-2026-6355, in `x/crypto/ssh`,
  never called).
* `google.golang.org/grpc` v1.83.2 → v1.85.0 and `github.com/hashicorp/go-plugin` v1.7.0 →
  v1.8.0, the plugin-protocol stack Terraform talks to.

DEPENDENCIES:

* `golang.org/x/oauth2` v0.37.0 → v0.38.0.
* Indirect dependencies brought to their latest minor versions, including
  `terraform-registry-address` v0.5.1.
* `github.com/dmalch/go-geni` stays at v1.31.1. Its `main` has only dependency bumps since then,
  and the provider requires the newer versions itself.
* CI and `make lint` pin golangci-lint v2.15.0.

No provider code changed. Plans are unaffected.

## 0.26.6

BUG FIXES:

* **A backslash in a profile, union or document field is saved as written.** go-geni
  replaced every `\\` with `\` in the JSON it sent, a step left over from the
  provider's first `CreateProfile`. A backslash before `t`, `n`, `r`, `b` or `f` was
  therefore stored as a control character (`C:\temp` became `C:`, a tab, `emp`), and
  any other backslash (`\o/`, a trailing `\`) made the request invalid JSON, so the
  apply failed with Geni's 500 maintenance page. A value without a backslash is sent
  exactly as before, so resources that never had one plan no changes
  (dmalch/go-geni#101).

DEPENDENCIES:

* `github.com/dmalch/go-geni` v1.31.0 → v1.31.1, for the fix above.

## 0.26.5

BUG FIXES:

* **A write retried after a rate limit is no longer sent with an empty body.** go-geni
  reused one request for every retry attempt, and the first attempt had already
  consumed its body, so a profile, union or document create/update that hit a 429, a
  401, a transient 5xx or an Incapsula block failed with
  `http: ContentLength=N with Body length 0` instead of being retried. Large applies —
  the ones that run into the rate limit — were the most exposed. The body is now
  rewound before each retry (dmalch/go-geni#97).
* **Emoji and other characters above U+FFFF are saved intact.** go-geni escapes every
  non-ASCII character in a request body, and wrote these as one five-digit escape,
  which JSON reads as four digits plus a stray character: 😀 in a name or `about_me`
  was stored as `ὠ0`, with no error. They are now sent as a UTF-16 surrogate pair
  (dmalch/go-geni#98).

DEPENDENCIES:

* `github.com/dmalch/go-geni` v1.30.0 → v1.31.0, for the two fixes above. Its new
  `geni api` command and `transport.Client.DoRaw` are not used here. The transport now
  adds `api_version` and `only_ids` only when a request lacks them, which changes
  nothing for the provider: it sets neither.
* `golang.org/x/crypto`, `mod`, `net`, `sync`, `sys`, `text`, `time` and `tools` move
  with go-geni's own bumps; `go mod tidy` reproduces them from the one-line edit.

## 0.26.4

SECURITY:

* `google.golang.org/grpc` v1.79.3 → v1.83.2. govulncheck reports 0.26.3 as
  reachable by GO-2026-6061, GO-2026-6348 (HTTP/2 DATA-frame heap exhaustion) and
  GO-2026-6443 (panic on a missing `:authority`/`Host`). They sit in the server half
  Terraform talks to over a local plugin socket, so the practical exposure is small,
  but every scanner flags the binary until it moves.

DEPENDENCIES:

* `github.com/dmalch/go-geni` v1.29.1 → v1.30.0. The new work is in the CLI and the
  `web/` packages (merge-center links, cookie discovery), none of which the provider
  imports, so no behaviour changes here.
* `terraform-plugin-log` v0.10.0 → v0.11.0, `golang.org/x/oauth2` v0.36.0 → v0.37.0.
* Built with Go 1.27.

## 0.26.3

BUG FIXES:

* **Updating a profile that belongs to a project we do not own no longer fails.**
  Update re-sent every project link, and linking a profile to a project is something
  only that project's owner may do, so a membership somebody else created — a public
  project's curators adding one of our ancestors — failed every later edit of the
  profile with "access denied", even though the profile itself had already been
  updated on Geni. Update now links only the projects the plan adds. It still does
  not unlink projects the plan drops.

## 0.26.2

BUG FIXES:

* Bump `github.com/dmalch/go-geni` to v1.29.1, which bounds every HTTP attempt with a
  timeout. A request that Geni accepted and never answered parked the provider
  indefinitely: the retry ladder only classifies requests that returned, so a silent
  hang consumed no attempt and surfaced no error.

## 0.26.1

BUG FIXES:

* Bump `github.com/dmalch/go-geni` to v1.29.0: a request blocked by Incapsula,
  the DDoS protection in front of Geni, is now retried instead of failing the
  resource on the first block. It was the last transient class that did not
  recover — 429s, 401s, `502`/`503`/`504` and transient network errors were
  already retried. Blocks get their own long backoff and a deliberately small
  attempt budget, since retrying into bot protection can prolong it. A single
  block during a large `terraform apply` no longer costs a whole re-plan and
  re-apply round.

## 0.26.0

FEATURES:

* The provider can now log in **once** instead of once a day. Geni's access
  tokens last 24 hours and the browser flow the provider has always used
  returns nothing to renew them with, so a `terraform apply` on a new day
  opened a browser. Supplying the OAuth application's client secret switches
  the login to Geni's server-side flow, which returns a refresh token; the
  provider then renews in the background and writes the result back to
  `~/.genealogy/geni_token.json`. Without a secret nothing changes.

  Two new provider attributes, `client_secret` (sensitive) and `client_id`,
  resolved in descending precedence:

  1. `GENI_CLIENT_SECRET` / `GENI_CLIENT_ID` (`GENI_SANDBOX_*` under the
     sandbox environment);
  2. the `provider "geni"` block;
  3. `~/.genealogy/config.json`, written by `geni config client-secret` in the
     [geni CLI](https://github.com/dmalch/go-geni) — so one command configures
     both tools, the way they already share a token cache.

  The id travels with the secret at each level: a level that supplies only a
  secret keeps the built-in application id, and a level that supplies only an
  id never picks up a secret belonging to a different application. Prefer the
  environment variable or the CLI config over the provider block — a secret in
  a `.tf` file tends to end up in version control.

  Getting a secret: your application's page under
  [Geni developer apps](https://www.geni.com/platform/developer/apps).
  Renewal is best-effort — if Geni rejects the stored refresh token the
  provider falls back to the browser, and if Geni is merely unreachable it
  reports that rather than opening one.

## 0.25.0

IMPROVEMENTS:

* Upgraded `github.com/dmalch/go-geni` from v1.21.1 to v1.28.0. The provider
  drives the same browser OAuth handshake and the same
  `~/.genealogy/geni_token.json` cache as the `geni` CLI, so its fixes land
  here too:
  * The OAuth callback listener no longer leaks. It was shut down only when
    the login succeeded, so Ctrl-C, the five-minute timeout and a state
    mismatch all left port 8080 held for the life of the process — and a
    `terraform apply` that had to authenticate after an interrupted one
    failed on a port its own predecessor was squatting.
  * A busy callback port is reported before a browser tab opens, rather than
    after.
  * The callback binds `127.0.0.1` instead of every interface. It carries an
    access token in its query string and had no business being reachable from
    the local network.
  * A login is no longer rejected outright when Geni's callback omits
    `expires_in`; the documented 24-hour lifetime is assumed instead of
    discarding a valid token.

BEHAVIORAL CHANGES:

* The token cache is written with mode `0600` instead of `0644`, through a
  temporary file and a rename. An existing world-readable cache is replaced on
  the next login. If something other than your own user account reads
  `~/.genealogy/geni_token.json`, it will stop being able to.
* The authorization screen is requested with `display=web` rather than
  `display=mobile`, so the consent page renders at desktop size. Same redirect
  target, same parameters — verified against the live API.

## 0.24.0

BREAKING CHANGES:

* The deprecated `use_profile_cache` and `use_document_cache` provider attributes
  have been removed (deprecated in v0.21.2, #111). The provider's always-on batch
  client already coalesces reads, so the preload-everything cache offered no
  benefit and was slow for large managed sets. Remove these attributes from your
  provider configuration. (#111)

## 0.23.2

BUG FIXES:

* `resource/geni_profile`: an in-place update no longer fails with "Provider
  produced inconsistent result after apply" on `created_at` when the profile's
  `created_at` changed on Geni out-of-band — for example after the profile
  absorbed a duplicate via a Geni merge, where the survivor inherits the older
  `created_at`. The planned (state-pinned) value is now preserved on Update, and
  the server value is reconciled into state on the next refresh. (#134)

* `resource/geni_union`: adding partners or children is now idempotent on apply.
  When Geni has already auto-merged the duplicate union server-side (identical
  partner set), the provider previously re-added an edge that already existed,
  failed with "access denied", and tainted the resource — forcing a spurious
  destroy/recreate and a manual `terraform untaint`. The provider now reads the
  union's live membership first, skips edges that already exist, and remaps to
  the surviving canonical union when the tracked union was absorbed. (#138)

## 0.23.1

BUG FIXES:

* Bump `github.com/dmalch/go-geni` to v1.21.1: transient Geni `502`/`503`/`504`
  responses (the "Geni Will Be Right Back!" maintenance page) are now retried
  with backoff instead of aborting the operation on the first attempt, and
  error output no longer dumps the full HTML body. A brief Geni
  maintenance/instability window during `terraform plan`/refresh no longer
  fails the whole plan. (#136)

## 0.23.0

BREAKING CHANGES:

* `resource/geni_profile`: the `unions` attribute is now read-only.
  It was previously declared `Optional + Computed`, but the provider
  has never sent `unions` to the Geni API — any HCL block setting
  `unions = [...]` was a no-op and must be removed from configuration.

BUG FIXES:

* `resource/geni_profile`: removing `UseStateForUnknown` from `unions`
  eliminates the root cause of the post-apply consistency error
  addressed by the #128 workaround. Plans now show
  `unions = (known after apply)` whenever the profile is updated,
  matching the fact that sibling `geni_union` create/destroy in the
  same apply can change the value.

## 0.22.5

IMPROVEMENTS:

* Bump `github.com/dmalch/go-geni` to v1.16.0. (#130)

## 0.22.4

BUG FIXES:

* `resource/geni_profile`: stop overwriting the `unions` computed set in
  state from the Geni API response captured during Create/Update. When
  sibling `geni_union` resources are being created or destroyed in the
  same plan graph, that response reflects an intermediate Geni state and
  caused Terraform to surface `Provider produced inconsistent result
  after apply` on `.unions`. The Read path now solely populates `unions`
  from the API on the next refresh. (#128)

## 0.22.3

BUG FIXES:

* `resource/geni_document`, `resource/geni_photo`: a `terraform destroy`
  now correctly observes the resource as gone on the next `Read`.
  Previously Geni's empty bulk-envelope reply (`{"results": []}`) to a
  singular `/api/<id>` GET against a deleted document or photo was
  silently unmarshaled into a zero-valued struct, so the provider
  treated the deleted resource as still present and reported drift
  (and acceptance tests' `CheckDestroy` fixture reported "still
  exists"). Fixed in go-geni v1.9.2 by translating that response shape
  into `ErrResourceNotFound`. (#123)

## 0.22.2

BUG FIXES:

* Retry HTTP/2 `RST_STREAM` errors (`CANCEL` / `REFUSED_STREAM`). Geni's
  HTTP/2 frontend cancels streams instead of returning 429 when a client
  exceeds its rolling rate-limit window, so a high-parallelism
  `terraform apply` (e.g. `-parallelism=200` against ~1k pending
  `geni_profile` creates) could cascade-fail once the window was
  exhausted. Those failures are now classified as transient and retried;
  the dynamic limiter re-tunes from `X-API-Rate-*` response headers on
  the next successful response. Ships in go-geni v1.9.1. (#122)

## 0.22.1

BUG FIXES:

* `resource/union`: clear `marriage` and `divorce` when the block is removed
  from configuration. The provider now calls go-geni's new `WipeEvents`,
  which POSTs `{"marriage": {"date": {}, "location": {}}}` — the only
  payload Geni's union endpoint honors as a clear. (Geni rejects
  `"marriage": null` with HTTP 500 and silently deep-merges `"marriage": {}`.)

## 0.22.0

FEATURES:

* New resource `geni_photo` and list resource `geni_photo`: manage Geni photos as code. Upload an image as a base64 `file` with a `file_name`, set `title` / `description` / `date` / `album`, and tag profiles via `profiles`; `location`, `guid`, `content_type`, `url`, and `sizes` are exposed as computed attributes. Supports `terraform import`, `terraform query` (the list resource), and the standard create/read/update/delete lifecycle. The photo binary is set at creation, so changing `file` replaces the photo. (#119, #120)

## 0.21.6

BUG FIXES:

* `geni_union`: a partial failure while building a union no longer leaks data on Geni. A union is assembled by creating temporary profiles and merging them into the real ones; when a `Merge` step failed, the orphan temporary profile was left live on Geni and untracked, and a failed `Create` also stranded the partially-built union — so the next apply created another. Now the orphan temporary profile is deleted on a failed merge, and a partially-built union is saved to state so Terraform tracks it and converges it on the next apply. (#118)

## 0.21.5

IMPROVEMENTS:

* Internal refactor: the provider's API clients and one-time init guard move from package-level globals onto the `GeniProvider` instance, so each provider instance is self-contained and `Configure` is unit-testable. No behavioural change. Relevant only to those building the provider from source. (#115)

## 0.21.4

IMPROVEMENTS:

* Internal refactor: the duplicated `convertToSlice` / `hashMapFrom` set helpers — previously copy-pasted across the profile, union, and document resource packages — are consolidated into a single `internal/tfset` package. No behavioural change; relevant only to those building the provider from source. (#113)

## 0.21.3

BUG FIXES:

* Batch client: a panic inside a batch-read worker goroutine is now recovered and delivered as an error to every request in that batch. Previously an unrecovered panic in a worker would crash the entire provider process and strand every concurrent read waiting on its response channel. (#112)

## 0.21.2

IMPROVEMENTS:

* Upgrade the `github.com/dmalch/go-geni` dependency from `v0.1.0` to `v1.2.0`, its first stable release. Every Geni resource now lives in its own sub-package reached through a typed accessor on the client façade (e.g. `client.Profile().Get`, `client.Union().AddChild`), and the OAuth callback server swapped `labstack/echo` for the standard library — dropping four transitive dependencies. The provider was migrated to the new API surface; runtime behaviour for every resource, data source, schema, and acceptance test is unchanged. Relevant only to those building the provider from source.

BEHAVIORAL CHANGES:

* The `use_profile_cache` and `use_document_cache` provider attributes are deprecated; setting either now emits a deprecation warning. The provider's always-on batch client already coalesces reads, so the preload-everything cache is redundant — and slow for large managed sets (hence the long-standing `-target` caveat). The attributes still function unchanged for now and will be removed in a future release; remove them from your provider configuration. (#111)

## 0.21.1

BUG FIXES:

* `geni_union`: `Read` (refresh) now clears `partners`, `children`, `foster_children`, and `adopted_children` when the collection has drained to empty on Geni. Previously an empty API list left the stale prior-state value in place, producing a permanent phantom diff on every `terraform plan` that only an otherwise no-op `apply` could clear. (#106)

## 0.21.0

IMPROVEMENTS:

* The Geni HTTP API client has moved to a standalone Go library at [`github.com/dmalch/go-geni`](https://github.com/dmalch/go-geni) (released as `v0.1.0`). The provider now consumes it as an external dependency. Runtime behaviour is unchanged — every resource, data source, list resource, schema, and acceptance test behaves identically to `v0.20.1`. This is relevant only to downstream Go projects that want to talk to the Geni API directly; for Terraform users there is nothing to change.

## 0.20.1

IMPROVEMENTS:

* Build: bump the declared Go version from 1.25.8 to 1.26 so the module floor matches the toolchain in use. CI picks the version up automatically via `go-version-file: 'go.mod'`. No source or behavioural change; relevant only to users building the provider from source.

## 0.20.0

FEATURES:

* `geni_profile`: new optional attributes `title`, `suffix`, and `occupation`, surfacing the matching Geni profile fields. Clearing them in HCL now sends `""` to Geni so the server-side value is genuinely removed. The new `geni_profile` data source returns the same three attributes as computed values.

## 0.19.2

BUG FIXES:

* Union: clearing an individual `marriage.date` or `divorce.date` sub-field now actually clears it on Geni. v0.19.1 shipped the wipe-then-rewrite plumbing for both profile and union Update paths, but the wipe sentinel was `"date": null` — which the profile endpoint honors but the union endpoint silently ignores. Switched to `"date": {}` (empty object), which Geni accepts uniformly on both endpoints. Adds a union acceptance test that locks in the behaviour. (#94)

## 0.19.1

BUG FIXES:

* Profile and union: clearing an individual date sub-field (e.g. `birth.date.end_month`, `marriage.date.day`) in HCL while keeping the rest of the date now actually clears it on Geni. The Update path performs a wipe-then-rewrite (one extra PATCH that nulls only the affected event's `date`, followed by the regular PATCH) — Geni's API deep-merges nested objects per-key, so a single PATCH with `"end_month": null` is silently dropped. Adds `geni.Client.WipeEventDates` and a small `event.EventNeedsDatePreWipe` helper that gates the extra PATCH to the case where it is actually needed. (#94)

## 0.19.0

FEATURES:

* New data source `geni_profile`: look up an existing Geni profile by `id` or `guid` (exactly one) without managing it. Honors the provider's `auto_update_merged_profiles` flag — when set, the data source walks the `merged_into` chain (up to 10 hops) to return the surviving profile.

IMPROVEMENTS:

* Profile resource: exposes `guid` as a computed attribute alongside the existing `id`, surfacing the globally unique identifier Geni assigns to each profile.

## 0.18.2

BUG FIXES:

* Profile: events (`birth`, `death`, `baptism`, `burial`) that the Geni API auto-creates from a sibling input — most visibly `death` when `cause_of_death` is set — no longer flap the refresh plan. The Read path now treats an event that carries only a server-generated name (no `date` and no `location`) as no event, so `state.death` stays null when the user did not author a `death` block in HCL. User-set events still round-trip because the schema validator already requires them to carry `date` or `location`. (#91)

## 0.18.1

BUG FIXES:

* Profile: `terraform import`, batched managed-resource Read, and the v0.18.0 `geni_profile` list resource now request `project_ids` from the Geni API and copy it into the `projects` attribute. Previously the field was omitted from the shared `fields=` query parameter, so state landed with `projects = null` and every subsequent `terraform plan` against an HCL `projects = [...]` showed a spurious in-place update — in large workspaces this masked real drift behind thousands of no-op changes. (#89)

IMPROVEMENTS:

* Testing: added acceptance tests that verify `terraform plan -generate-config-out` produces a no-diff HCL config for `geni_profile`, `geni_document`, and `geni_union` via the `terraform-plugin-testing` 1.16 `GenerateConfig` ImportState mode. The framework's auto-implemented `GenerateResourceConfiguration` RPC (shipped on `terraform-plugin-framework` v1.19.0 since v0.17.0) round-trips cleanly for every attribute the API returns — the seed configs intentionally exclude set-only attributes (`projects` on profile/document; `text` / `file` / `file_name` on document) because the generated HCL omits them and the framework requires a no-op plan. (#85)

## 0.18.0

FEATURES:

* List resources: added Terraform 1.14 `list "geni_profile" "..." {}` and `list "geni_document" "..." {}` blocks so `terraform query` discovers existing managed profiles and uploaded documents on the Geni account without needing numeric IDs up-front. Each result carries an `identity = { id = "..." }` that pastes directly into a `import {}` block — closing the discover-then-import workflow. Backed by `/api/user/managed-profiles` and `/api/user/uploaded-documents`; results stream page-by-page through the existing rate-limited `*geni.Client`. Union list is deferred — the Geni API has no enumeration endpoint. (#82, #87)

IMPROVEMENTS:

* Profile and document: exposed `NewEmptyResourceModel()` constructors that return a model whose collection fields carry typed-null defaults matching the schema. Used by the list resources to seed a from-scratch model before `ValueFrom` runs; the managed-resource Read paths continue to seed via `req.State.Get`. (#87)

## 0.17.1

BUG FIXES:

* Import: plannable `import {}` blocks that pass the resource via the typed `identity` attribute (Terraform 1.12+ `import { identity = { id = "..." } to = ... }`) now work. The import-time validation introduced in v0.17.0 only inspected the legacy string ID, which is empty in plannable mode, so every plannable import failed with a spurious `<Resource> not found` diagnostic. The handler now reads from `req.Identity` when its `Raw` is non-null. (#84, #86)
* Profile: importing or refreshing a profile that the Geni API returns with flat top-level name fields (`first_name`, `last_name`, etc.) and an empty localized `names` map now hydrates an en-US entry from those flat fields. Previously the `names` attribute came back null and the next plan showed a spurious in-place update recreating the locale entry; this also unblocks plannable imports for the common single-locale case. (#86)

IMPROVEMENTS:

* Testing: modernized identity coverage on `geni_document`, `geni_profile`, and `geni_union` — every happy-path apply now asserts `statecheck.ExpectIdentity` + `statecheck.ExpectIdentityValueMatchesState`, and one acceptance step per resource exercises the Terraform 1.12+ plannable-import flow via `ImportStateKind: resource.ImportBlockWithResourceIdentity`. (#84, #86)
* Testing: added unit-test coverage for the new flat-name fallback (both `namesWithFlatFallback` directly and end-to-end through `ValueFrom`), in the repo's gomega/`t.Run` convention. (#86)
* Testing: pointed the project acceptance tests at writable sandbox projects (`project-8`, `project-9`); the previously hardcoded `project-6` is not accessible to the test account and was failing with `Access Denied`. Also switched the multi-project assertion from positional `AtSliceIndex` to `SetExact` since `projects` is a set. (#86)

## 0.17.0

BUG FIXES:

* Batch read: a `geni_document`, `geni_profile`, or `geni_union` that no longer exists on Geni is now removed from state cleanly when refreshed through the concurrent batch path. The bulk endpoints silently omit missing IDs from their response; the batch client now translates that omission into `ErrResourceNotFound` so the Read handlers' existing not-found branch runs `resp.State.RemoveResource`. Previously the synthesized error was generic, the resource stayed in state with all fields zeroed out, and every subsequent `terraform plan` failed refresh on the same row until it was manually `terraform state rm`'d. (#80)
* Import: `terraform import` for `geni_document`, `geni_profile`, and `geni_union` now validates the supplied ID against the Geni API before writing state. A non-existent ID surfaces a clear `<Resource> not found` diagnostic instead of succeeding silently and producing a zombie state row that fails every subsequent refresh. (#80)

BEHAVIORAL CHANGES:

* Import: each `terraform import` now performs one additional GET against the Geni API to verify the ID exists before falling through to the framework's standard import-then-refresh flow. When `use_document_cache` / `use_profile_cache` is enabled, the framework's follow-up Read is served from cache so only the validation GET hits the API; unions have no cache and always cost two GETs per import. The trade-off is intentional: it eliminates the silent-success path that previously left unrecoverable zombie state rows.

IMPROVEMENTS:

* Testing: added unit-test coverage for the batch client's response-to-request dispatch logic and for the new import validation paths, both in the repo's gomega/`t.Run` convention. Added acceptance tests that exercise the import-non-existent-id path against the live sandbox API for all three resources.
* Documentation: documented the unit-test conventions (gomega dot-import, `RegisterTestingT(t)` per sub-test, same-package tests) in `CLAUDE.md` so contributors find the pattern without reverse-engineering it.
* Maintenance: dependency updates (`labstack/echo/v4`, grouped `go_modules` bumps) and CI action updates (`goreleaser/goreleaser-action`, `actions/setup-go`).

## 0.16.4

FEATURES:

* Union: added `foster_children` and `adopted_children` attributes on `geni_union` that map to Geni's `relationship_modifier=foster|adopt` edges. Each child appears in exactly one of `children`, `foster_children`, or `adopted_children`; the three sets must be disjoint. The provider passes the correct modifier through to `AddChild`/`AddSibling` on create and update, and splits the API's subset arrays back out on read so drift surfaces naturally.
* Union: changing a child's relationship modifier between applies (e.g. moving an id from `foster_children` to `adopted_children`) now emits an attribute warning — Geni has no API to re-tag an existing edge, so the change must be made on Geni.com first.

IMPROVEMENTS:

* Tooling: upgrade `golangci-lint` to v2.11.4 and migrate `.golangci.yml` to the v2 schema. The pinned binary is installed locally via `make lint` (into `bin/`) and in CI via `golangci-lint-action`, so the tool version no longer drifts.
* CI: add a linting step to the `ci.yaml` workflow that was previously build+test only.
* Code quality: fixed pre-existing lint findings surfaced by the upgrade (forcetypeassert on a schema downcast, gofmt drift in the profile package, an unused blank in a range clause, and a `WriteString(fmt.Sprintf(...))` callsite in the geni client).

## 0.16.3

SECURITY:

* Provider: generate a cryptographically random OAuth2 state parameter and validate it in the callback to prevent CSRF attacks.
* CI: add explicit read-only permissions to the CI workflow.

IMPROVEMENTS:

* Provider: support `GENI_ACCESS_TOKEN` and `GENI_USE_SANDBOX` environment variables as fallbacks for provider configuration, following the standard Terraform provider pattern.
* Testing: extract shared test helpers, add `CheckDestroy` verification for profiles and documents, add import state tests for all resource types, and read access token from environment variable instead of requiring source code edits.
* Testing: add unit tests for OAuth2 callback state validation, event converters, provider utils, and union validator.
* Maintenance: dependency updates (`google.golang.org/grpc`, `terraform-plugin-framework`, `terraform-plugin-go`, `terraform-plugin-testing`, `setup-terraform`, `setup-go`, `ghaction-import-gpg`) and grouped Dependabot updates by ecosystem.

## 0.16.2

BUG FIXES:

* Provider: redact `access_token` from debug log output to prevent credential leakage.
* Provider: replace panic with a returned error when cache initialization fails.
* Profile: fix `FistName` typo in internal `NameModel` struct field (renamed to `FirstName`).

## 0.16.1

IMPROVEMENTS:

* Maintenance update to dependencies (`golang.org/x/oauth2`, `golang.org/x/crypto`, `terraform-plugin-framework`, `terraform-plugin-testing`, `terraform-plugin-log`, `labstack/echo`, `onsi/gomega`, `cloudflare/circl`) and CI actions (`actions/checkout`, `actions/setup-go`, `golangci-lint-action`, `goreleaser-action`) to ensure compatibility and security.

## 0.16.0

FEATURES:

* Resources: added identity handling for `geni_profile`, `geni_document`, and `geni_union`. Resources now implement the Terraform Plugin Framework identity APIs, expose an identity schema (id) required for import, and persist identity data returned by the API.

## 0.15.3

IMPROVEMENTS:

* Profile: added validation of the `names` and `about` map to ensure locale keys are formatted correctly as per BCP 47 standards.

## 0.15.2

FEATURES:

* Profile: added a state upgrade path to automatically migrate prior state where `about` was a single string into the new `about` map shape. When upgrading, the previous `about` string is moved into the `"en-US"` locale key. Empty values are converted into a null map.

## 0.15.1

BUG FIXES:

* Fixed the build issue in the previous release.

## 0.15.0

FEATURES:

* Profile: added support for localized "about" text. The `about` attribute for the `Profile` resource is now a map of locale -> string and is backed by the Geni API's `detail_strings` field. The provider converts between `detail_strings` and the Terraform `about` map and falls back to `en-US` when necessary.

IMPROVEMENTS:

* Provider: token cache path now respects `use_sandbox_env` and uses a separate cache file (`~/.genealogy/geni_sandbox_token.json`) when sandbox mode is enabled.

BREAKING CHANGES:

* The `about` attribute type changed from a single string to a map (locale -> string). Review your state or code that references `geni_profile.about` to ensure it handles the new map shape.

## 0.14.10

IMPROVEMENTS:

* Maintenance update to dependencies to ensure compatibility and security.

## 0.14.9

IMPROVEMENTS:

* Retry logic for Geni API requests now handles "connection reset by peer" errors as retryable, improving resilience to transient network issues.

## 0.14.8

BUG FIXES:

* Fixed an issue where the `Profile` resource was not correctly removing `cause_of_death` attribute.

## 0.14.7

BUG FIXES:

* Fixed an issue where the `Profile` resource was not correctly removing events.

## 0.14.6

IMPROVEMENTS:

* Retry logic for Geni API requests has been improved to handle network timeouts and other transient errors more effectively.

## 0.14.5

IMPROVEMENTS:

* Retry logic for Geni API requests has been improved to handle DNS resolution and broken pipe errors more effectively.

## 0.14.4

IMPROVEMENTS:

* Update the timeout handling to avoid rate limiting issues with Geni API.

## 0.14.3

BUG FIXES:

* Fixed status refresh of profiles that were already removed in Geni.

## 0.14.2

BUG FIXES:

* Fixed the deletion of profiles that were already removed in Geni.

## 0.14.1

IMPROVEMENTS:

* Optimized the automatic updating of unions for merged profiles during state refresh.

## 0.14.0

FEATURES:

* Implemented support for nicknames as a new optional field in profiles.

## 0.13.2

IMPROVEMENTS:

* Updated batch processing functions to eliminate duplicate IDs using a hashset. This ensures optimized and accurate
  request handling for unions, profiles, and documents, simplifying the logic for single and multiple ID processing
  scenarios.

## 0.13.1

BUG FIXES:

* Fixed an issue where the `Profile` resource was not correctly handling computed subfields in the `current_residence`
  field.

## 0.13.0

FEATURES:

* Added support for `current_residence` field in the `Profile` resource.
