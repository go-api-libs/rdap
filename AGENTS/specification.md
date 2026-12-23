## The recordings and the specification

`api/interactions.json` holds four lookups through rdap.org, chosen so that
no answer names a person. Many registrars give a named contact for abuse, so
read a new recording for names before it is committed.

| Lookup | Shows |
|---|---|
| `example.com` | Verisign's answer for `.com`: a reserved name, signed, so with `dsData` |
| `google.com` | a registrar's name at Verisign, with its links and a contact for abuse |
| `get.dev` | Google's registry for `.dev`: `eventActor`, `zoneSigned`, remarks, and a card whose `type` is a list where Verisign's is a string |
| `denic.de` | the 404 rdap.org answers itself for an ending with no RDAP service |

There is no test that records. To record another answer, write one as
[devtool's guide](https://github.com/MarkRosemaker/devtool/blob/main/docs/new-api-library.md)
says, and wait between lookups: rdap.org answers 429 to an address that asks
too often.

Three things are not as the recordings alone would have them:

- **A name nobody holds is not recorded.** Verisign answers 404 with the
  content type of a body and no body, and the generated replay test expects
  the typed error of every recorded 404. `TestNobodyHolds` keeps that answer,
  from a server of its own.
- **The 429 in `api/openapi.json` is described by hand**, from a run that
  asked too often. Nothing records it on purpose.
- **`VCard`, `VCardProperty`, `VCardParameters` and `VCardText` in
  `api/openapi.json` are written by hand**, after RFC 7095: the two
  registries disagree on whether a parameter is a string or a list, which the
  tools cannot settle from recordings, and a structured value such as an
  address is a list by the RFC, though none is recorded.
