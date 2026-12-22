## Recording

`make record` runs `TestRecord` in `pkg/rdap/record_test.go` and replaces
`api/interactions.json`. RDAP takes no key, so the test reads no variable:
the flag `-record`, which `make record` sets, is what lets it onto the
network.

What it asks, through rdap.org, and why:

| Lookup | Shows |
|---|---|
| `example.com` | Verisign's answer for `.com`: a reserved name, signed, so with `dsData` |
| `google.com` | a registrar's name at Verisign, with its links and a contact for abuse |
| `get.dev` | Google's registry for `.dev`: `eventActor`, `zoneSigned`, remarks, and a card whose `type` is a list where Verisign's is a string |
| `denic.de` | the 404 rdap.org answers itself for an ending with no RDAP service |

A name nobody holds is asked too, by a client that does not record: Verisign
answers 404 with the content type of a body and no body, and the generated
replay test expects the typed error of every recorded 404. `TestNobodyHolds`
keeps that answer, from a server of its own.

rdap.org answers 429 to an address that asks too often, so the test waits
between lookups. The 429 in `api/openapi.json` was recorded by a run that did
not wait and is kept, described by hand; no run records it on purpose.

Nothing is masked by hand, and nothing recorded belongs to an account. The
names are chosen so that no answer names a person: many registrars give a
named contact for abuse, as MarkMonitor does at Google's registry, which is
why `web.dev` is not recorded. Read a new recording for names before it is
committed.

The session's network must allow `rdap.org` and each registry it redirects
to: `rdap.verisign.com` and `pubapi.registry.google` for the lookups above.
To record another registry's answer, add a name of that ending whose answer
names no person, and allow the registry's host.

`VCard`, `VCardProperty`, `VCardParameters` and `VCardText` in
`api/openapi.json` are written by hand, after RFC 7095: the two registries
disagree on whether a parameter is a string or a list, which the tools cannot
settle from recordings, and a structured value such as an address is a list
by the RFC, though none is recorded.
