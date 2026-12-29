# urn-lib-go

Amalit URN compose / parse / normalize for Go.

Paired with [`urn-lib-js`](https://github.com/amalitlab/urn-lib-js). Both
implementations run the **same conformance corpus** (`fixtures/corpus.json`) —
the corpus is the contract, so the two languages cannot drift. This exists to
replace the copy-pasted URN parsers that had already drifted across
amalit-server / portal / docs / cli (amalit-server#239, #693).

## URN scheme

New URNs are always emitted with the `ama:` scheme. For input, `ama:`, the
pre-rename `hrn:` (Hadron Resource Name) and the legacy `urn:` are all accepted
forever and normalize to `ama:`. `ama`, `hrn` and `urn` are reserved root words (`hrn` and `urn`
were reserved before the rename; `ama` was added by it). An existing org or handle named `ama` stays readable but cannot be
created or renamed: parsing is lenient, creating is strict. Check before adopting.

`IsFlatV2` and `IsParserCanonical` answer true only for the canonical `ama:` spelling, so an
`hrn:` or `urn:` input is false by design (it parses, but it does not round-trip).
`ParseFor` keeps a stored row's URN as written (scheme differences are tolerated, #239), so a
store may hold both `hrn:` and `ama:` rows until its owner migrates them; this library does
not rewrite stored rows.

## Status

**Increment 1 — v1-parity core.** Ports the pure, self-contained slice of
`amalit-server/src/lib/urn.ts` verbatim, behind the shared corpus:

- **scheme** — `HasSchemePrefix`, `NormalizeScheme`, `CanonicalScheme`, `LegacyScheme`
- **registry** — the locked type registry (`CoreTypes`, `RoleMarkers`, reserved slugs, …)
- **normalize** — `NormalizeUrnForLookup`, `LegacyMemoryUrnToCanonical`, `AgentSlugFromUrn`
- **slug** — `ValidateAtomShape`, `ValidateUserSlug`, `ValidateOrgSlug`, `DeriveSlugFromName`
- **legacy** — `ParseUrnInput`, `FormatUrn`, `ValidateUrnType` (the pre-021 surface)
- **parser** — `ParseUrn` (the canonical-form parser, D11 cats 1 + 4), `IsParserCanonical`, `ToParserCanonical`
- **compose** — `FormatCanonicalUrn`, `ComposeNodeUrn`, `ComposeEdgeUrn`
- **errors** — `ParseError` + the machine-stable `Reason` codes

Not yet ported (later increments, gated by the same corpus): the **qualification**
family (`AssertFullyQualifiedUrn`, `SplitNodeUrn`) and the install/migration
helpers, then the **grammar-v2 flat forms** (amalit-server#694).

## Usage

```go
import urn "github.com/amalitlab/urn-lib-go"

urn.NormalizeUrnForLookup("acme.com::specs::cor:urn") // "acme.com:specs:cor:urn"

if err := urn.ValidateOrgSlug("Acme.com"); err != nil {
    var pe *urn.ParseError
    if errors.As(err, &pe) {
        fmt.Println(pe.Reason) // "slug-not-lowercase"
    }
}
```

## The conformance corpus

`fixtures/corpus.json` is a synced copy of the canonical corpus in `urn-lib-js`.
Each case is `{ fn, in, out?, throws? }`; `corpus_test.go` runs every case.
**Add behavior by adding a corpus case**, not by editing a test in one language.

Provenance of the trailing white space rows (corpus v40, urn-lib-go#63): they were written in `urn-lib-js` (#84) and
copied here byte for byte, with no generator; `fixtures/corpus.json` is identical in the two libraries, `_meta`
included, so a note about a row lives here and not in the file. The rows cover every expected type, the refused
characters, a trailing U+200B (not covered by the rule, so accepted) on node, edge and memory, and white space before a `#data`
fragment or an `@<instance>`. The v41 rows (urn-lib-go#67: inner white space stays accepted, and an inner line feed
after a type prefix is refused) were copied the same way.

```bash
go test ./...
```

<a id="actions"></a>

## Event codes (grammar v2)

`ama:eventcode:<root>:<agent-slug>:<code>` has exactly two segments after the root,
keyed on the Team Agent (cor:urn:010:01). Use `ComposeEventCodeUrnV2`; it parses
through `ParseUrnV2`, renders its own `eventcode` display badge and normalizes a
legacy `urn:` prefix to `ama:`. The code follows the shared atom rule (a dotted
code such as `task.finish.open-children` is valid, at most 64 characters). It has
no v1 equivalent; `ParseUrn` rejects it with `unknown-type`.

The type was called `action` before corpus v26. `ama:action:…` is never accepted
or normalized as a legacy spelling of `eventcode`: `action` is no longer a
registered type (the word stays reserved for grants), so the string is refused
like any unregistered type word (`unknown-type`; the unknown chip in
`ParseDisplayUrn`).

## App events (grammar v2)

`ama:appevent:<root>:<app-slug>:<event-id>` has exactly two segments after the root,
keyed on the App (cor:urn:010:01). Use `ComposeAppEventUrnV2`; it parses through
`ParseUrnV2`, renders its own `appevent` display badge and normalizes a legacy `urn:`
prefix to `ama:`. The event id follows the shared atom rule (at most 64 characters);
`#data` is refused. It is v2-only and has no v1 equivalent; `ParseUrn` rejects it with
`unknown-type`.

## Grants (grammar v2)

`ama:grant:<root>:<app-slug>:<grant-id>` has exactly two segments after the root,
keyed on the App (cor:urn:010:01). Use `ComposeGrantUrnV2`; it parses through
`ParseUrnV2`, renders its own `grant` display badge and normalizes a legacy `urn:`
prefix to `ama:`. The grant id follows the ordinary atom charset and length rules
(at most 64 characters), without a UUID-only restriction; `#data` is refused.

Current behavior: the v1 `ParseUrn` registry does not include `grant`, so it
returns `unknown-type`. The greenfield-v2-only policy remains Proposed in the
spec; this records the library's current behavior, not a ruled v1 rejection.
Org-scoped grants and PrincipalGrant rows are outside this shape.

## App keys (grammar v2)

`ama:appkey:<root>:<app-slug>:<key-id>` addresses one credential of an App
(cor:urn:010:01, App key row; Decided, Holger 2026-11-26, answer A on
amalit-server#4528). It has exactly two segments after the root, like
`ama:grant`. Use `ComposeAppKeyUrnV2` with the key's id; it parses through
`ParseUrnV2`, renders its own `appkey` display badge, normalizes a legacy
`urn:` prefix to `ama:` and refuses a `#data` fragment. The key id follows the
ordinary atom charset and length rules (at most 64 characters) — the server's
Prisma default is a cuid and its client extension mints its own ids, so more
than one shape exists and no id format is matched. The leaf is never the key's
label, preview or hash; the URN is computed, not stored, so renaming the App
re-addresses every key (old spellings keep resolving through the App's rename
alias, `cor:urn:030:01`), so persist the **key id**, not the URN string. The word `appkey` was already in the v2 type list
before this release (reserved), so what this change adds is the arity rule,
the typed composer and the display badge. Current behavior: the v1 `ParseUrn`
registry does not include `appkey`, so it returns `unknown-type`.

## AI service configs (grammar v2)

`ama:aiconf:<root>:<owner-kind>[:<owner-slug>]:<name>`: the kind word after the
root decides the arity. `org` takes exactly two segments (`ama:aiconf:acme.com:org:default`),
`app` and `agent` exactly three (`ama:aiconf:acme.com:app:mealplan:default`); any
other kind word is refused as `invalid-segment-shape`, including `server`, because an
AmalitServer owner has no URN form. Under the reserved roots `server` and `platform`
the type takes exactly one part, the name (`ama:aiconf:server:default`). Build one
with `ComposeUrnV2("aiconf", root, ...)`; a name ending in `-` or `_` is refused as an
invalid atom. Whether the kind matches the config's real owner is resolution, in amalit-server.

## Secrets (grammar v2)

Two shapes, decided by arity: the flat `ama:secret:<root>:<name>` (org or user
root plus one name; `ama:secret:acme.com:app` is a flat secret named `app`) and the
App shape `ama:secret:<root>:app:<app-slug>:<name>` with the literal lowercase
`app` marker (`APP`, `memory`, `org`, `agent`, `user` there name no shape). Two
parts, and any other longer form, are `invalid-segment-shape`; slug and name follow
the ordinary atom rules; a reserved root (`server`, `platform`, any case) never takes
the App shape. Build with `ComposeSecretUrnV2` / `ComposeAppSecretUrnV2`; tell the
shapes apart with `ParseSecretUrnV2` (`OwnerKind` `app` with `AppSlug`, or `root`)
instead of re-deriving the arity. `ParseSecretUrnV2` refuses a well-formed URN of
another type as `wrong-type`. The superseded v1 `::` App/memory spelling
(`ama:secret:<root>::<app|memory>:<slug>::<name>`) is refused by `ParseUrn`, never
normalized; the v1 spellings of the flat shape stay accepted.

## Tickers and agent tasks (grammar v2)

`ama:ticker:<root>:<app-slug>:<ticker-slug>` and
`ama:agenttask:<root>:<app-slug>:<handle>` each have exactly two segments after
the root. Use `ComposeTickerUrnV2` with the ticker's permanent derived slug and
`ComposeAgentTaskUrnV2` with the task's handle, emitted lower case (ruling
0278): the URN is computed at read time from org, App and handle, entirely in
lower case, so `AT3.405` composes as `…:at3.405`. Both parse through
`ParseUrnV2`, render their own display badge, and normalize a legacy `urn:`
prefix to `ama:`. They have no v1 equivalent; `ParseUrn` rejects them with
`unknown-type`.

Task handles follow the shared URN atom rule (letters/digits, dots, underscores
and hyphens, at most 64 characters) and are task-scoped and permanent (ruling
0065). A 32-hex or cuid id is valid in the handle leaf; root-name registration
restrictions do not apply to that leaf. Parse stays case-insensitive and keeps
the leaf verbatim; the lower-case form is the composer's emission, not a parse
normalization. That emission fold is ASCII-only (A–Z): a handle containing a
non-ASCII character — U+212A (KELVIN SIGN) or U+0130, say — is left as typed
and refused by the atom charset, exactly as before the ruling and identically
in urn-lib-js; the shared corpus (v25) pins both inputs as `invalid-charset`.
A Unicode-aware lower-case would fold both to plain ASCII here while urn-lib-js
answers differently for U+0130, so the two libraries would disagree.

## Federation: `<urn>@<instance>` is refused (reserved, not built)

`@` is reserved as the cross-server delimiter (`cor:urn:010:02`): `<urn>@<instance>`
names an entity on an off-federation server. Resolving it is later work, so a
complete URN followed by `@<instance>` is refused with the typed reason
`federation-not-supported` (`ReasonFederationNotSupported`, offending segment
`@<instance>`). It is never parsed, and the suffix is never stripped back to a
local URN:

```go
urn.ParseUrn("ama:node:acme.com:mem:loc@other.example")   // ReasonFederationNotSupported
urn.ParseUrnV2("ama:user:holger@other.example")           // ReasonFederationNotSupported
urn.ParseUrn("ama:mem:a@b:slug")                          // "unknown-type", as before
urn.ParseUrnV2("ama:secret:acme.com:app:ops:ke@y")        // "invalid-charset", as before
```

The URN is the text before the **last** `@` (a v1 URN may carry an `@<handle>`
owner), judged by the same function: `ParseUrn` takes either grammar,
`ParseUrnV2` and its typed parsers take flat v2 only. The instance must be a
dotted hostname (two or more labels of letters, digits and inner hyphens, 1-63
characters each). Anything else keeps the reason it had before, and no accepted
input changes.

The boundary gate refuses the same inputs. `AssertFullyQualifiedUrn`, and
`SplitNodeUrn` / `SplitEdgeUrn` (which call it), return a `*NotQualifiedError`
whose `ParseCause` is the federation refusal; `Unwrap` exposes it, so
`errors.As` reaches the `*ParseError` through the qualification error. A bare
input (no `ama:` prefix) is judged as the expected type. The gate also
refuses, with the same cause, when it would itself accept the text before the
last `@` for the expected type and the suffix is a dotted hostname, even where
`ParseUrn` refuses that text (for example `@holger:notes@other.example`). The
grammar allows one suffix: an input with stacked suffixes is refused with no
`ParseCause`. A suffix that is not a hostname keeps the answer it had before:

```go
err := urn.AssertFullyQualifiedUrn("ama:node:acme.com:mem:loc@other.example", "node")
var qe *urn.NotQualifiedError // errors.As(err, &qe) is true
var pe *urn.ParseError        // errors.As(err, &pe) is true; pe.Reason == ReasonFederationNotSupported
```

The gate refuses a scheme that is not written in lower case (`AMA:`, `Hrn:`), as `ParseUrn` does. It never
reads one as a bare path. The refusal also holds with an `@<instance>` suffix, and it carries no `ParseCause`.

The gate also refuses any input that does not start with an ASCII letter, a digit or `@` (urn-lib-go#56,
cor:urn:010:01), and it trims nothing. White space in front (a space, a tab, a no-break space, a byte-order mark),
punctuation, any other non-ASCII character and an empty string are all refused, so a lower-case scheme after white
space and a bare path behind punctuation are refused too. The answer is a `*NotQualifiedError` with no
`ParseCause`, from `AssertFullyQualifiedUrn` and from `SplitNodeUrn` / `SplitEdgeUrn`. This rule checks only the front,
and it trims nothing: a caller that fed the gate text with leading white space must trim it first.

The gate also refuses, the same way, an input whose **last character** is white space (urn-lib-go#63, the twin of
urn-lib-js#80): `ama:node:acme.com:specs:foo ` and the bare form, **for every expected type** (node, edge, memory, org,
user, agent, app and secret). A space, a tab, a newline, U+0085, U+00A0, U+FEFF and the other characters of
`isTrailingWhiteSpace` are refused; the list is written out in `qualify.go`, not `\s` (Go's `\s` is ASCII only and
JavaScript's misses U+0085), so the two libraries cannot drift. Only the last character of the input is judged: white
space before a `#data` fragment or before an `@<instance>` is not trailing, white space inside the URN is unchanged, and a
trailing U+200B (or `-`, or `.`) stays accepted.

The gate is **read-tolerant of white space that is not the last character**, by ruling QAGD = b (Holger, 2026-12-26,
[urn-lib-js#80](https://github.com/amalitlab/urn-lib-js/issues/80#issuecomment-8102955829); urn-lib-go#67, the twin of
urn-lib-js#87): a stored loc with white space inside it stays readable. A space, a tab, U+00A0 or U+0085 inside a node or edge
loc is accepted, and `SplitNodeUrn` and `SplitEdgeUrn` return the loc as written; so is a line feed or U+2028 in the flat
spelling (`acme.com:specs:foo<LF>bar`). The `ama:`-prefixed spelling does **not** tolerate an inner line feed: it refuses it
(the prefixed shape test is a `.+`, and Go's `.` does not match a line feed), pinned as a refusal in the corpus as measured.
An inner U+2028 after a prefix is accepted here (Go's `.` matches it), where `urn-lib-js` refuses it, so that case is not a
shared row; whether to tolerate or refuse either is open until it is known whether a stored loc holds one. White space before
a `#data` fragment stays in the loc (`acme.com:specs:foo #data` splits into the loc `foo ` and the fragment `data`). As in the
trailing rule, only the last character of the input is judged. Refusing white space inside a loc that is being **written** is
the write side's rule (the server's), never the gate's. The shared corpus pins these as stays-accepted rows and that refusal
(v41, copied from `urn-lib-js` at its merge of #89 byte for byte).

After the `@<handle>` sigil comes an ASCII letter or digit, in bare input and after a type prefix (urn-lib-go#58,
cor:urn:010:01). A space, an invisible character, a second `@`, any other character or nothing at all there is
refused the same way, with no `ParseCause`. A handle in upper case is still accepted.

A **bare** input that begins `@ama:`, `@hrn:` or `@urn:` (the whole word, in any case) is refused the same way, before the federation check, so it
carries no `ParseCause` (urn-lib-go#58 item 2, v44, copied from `urn-lib-js` at its merge of #95 byte for byte). It covers the doubled-colon form
(`@ama::notes::x`) and every expected type. The prefixed form (`ama:node:@ama:notes:x`) and a longer word (`@amanda:`) are unchanged; the memory
part `@ama:notes` that `SplitNodeUrn` returns for the prefixed form is itself a bare input, and is refused when fed back to `SplitMemoryUrn` or
`AssertFullyQualifiedUrn`.

A malformed `@<handle>` where a handle is allowed is reported **without** its sigil (`-x` for `@-x`, `@x` for `@@x`, the bare
characters of a 65-character handle with `slug-too-long`); a lone `@` reports its whole path segment (`agent:@:s`); and a type
marker in the first segment does not move the handle position (`urn:agent:agent:@holger::triage`, and its `memory:` and `app:`
forms, answer `invalid-charset` with `@holger`). Where no handle is allowed the `@` stays in the segment (`urn:user:@holger`).
The shared corpus pins these from v43 (urn-lib-js#92, Victor's decision table on amalit-client#55), copied from `urn-lib-js` at
its merge of #93 byte for byte.

`SplitMemoryUrn` splits a fully-qualified memory URN into `MemoryURN` (flat, colon-joined), `Container` (the atoms
before a role marker; every atom when there is none), `Marker` and `Value`, and `Trailing`. The marker is the first
atom after the root that is one of `priv`, `app-user`, `group-mem` (each takes a value) or `system`, `app-mem` (none);
any other atom, `anon` included, is ordinary path and is never refused. A v1 `::` URN and its flat v2 spelling return
the same parts, and a `#` fragment is refused with no `ParseCause`, as `ParseUrn` refuses it. Companion of
urn-lib-js's `splitMemoryUrn`: both run the same corpus rows.

`ParseDisplayUrn` renders a chip and validates nothing: it shows a federated
input as given, suffix intact (never stripped).

## Root registration policy

`ValidateOrgSlug` admits dotted and undotted organization names. Both it and
`ValidateUserHandle` reject 32-hex/cuid-shaped roots (`root-id-shaped`) and the
reserved root words `ama`/`urn` (`reserved-word-slug`). New handles remain
dot-free. Bare-name, lowercase, charset and length checks remain in place.

Both also refuse a root whose lower-cased form **starts with `tmp-`** (`reserved-word-slug`; QAHQ = a, Holger 2026-12-27,
cor:urn:010:01): no person or org takes such a root, on any server, because a server's temporary handles use that prefix. It is
tested beside the reserved words and before the shape check, so a bare `tmp-` and `TMP-x` answer `reserved-word-slug`, and
`tmp-x.com` is refused as an org root too. It is a root rule only: `ValidateUserSlug` still accepts `tmp-x`, and parsing,
qualifying and formatting a URN whose root is `tmp-ab-cd` are unchanged (`ama:node:tmp-ab-cd:mem:loc` qualifies). **Release
note:** a caller must not run these validators on a name it already holds (a stored root or handle that starts with `tmp-`); they
are for claiming a new name. The shared corpus pins this from v42, byte for byte with urn-lib-js.

This is create/rename policy. Generic slug validation, URN parsing and
composition remain lenient so existing stored URNs and ID-shaped task leaves
still round-trip. The obsolete `org-root-not-dotted` reason is retired.

## License

MIT © Baragaun, Inc.
