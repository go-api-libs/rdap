```sh
go get github.com/go-api-libs/rdap
```

RDAP is public: the client takes no key and reads no variable.

```go
c, err := rdap.NewClient()
if err != nil {
	return err
}

d, err := c.GetDomain(ctx, "example.com")
switch {
case rdap.IsNoService(err):
	// the domain's ending has no RDAP service: no registry was asked
case rdap.IsNotFound(err):
	// the registry answered: nobody holds the domain
case err != nil:
	return err
}

due, ok := d.Expires()       // 2027-08-13 04:00:00 +0000 UTC, true
registrar := d.Registrar()   // "RESERVED-Internet Assigned Numbers Authority"
ns := d.NameserverNames()    // ["elliott.ns.cloudflare.com", "hera.ns.cloudflare.com"]
```

`GetDomain` returns the whole answer, an `rdap.Domain`: its events, entities,
nameservers, states, signing and notices. The three helpers read from it what
is asked most.

## What it asks

The client asks `https://rdap.org/domain/NAME`. rdap.org keeps IANA's list of
which registry answers for which ending and redirects there, as to Verisign
for `.com` and to Google's registry for `.dev`; the client follows. Code that
uses the library needs to reach rdap.org and each registry it is sent to.

## What registries do differently

- **No RDAP service.** Some endings have none, `.de` among them: rdap.org
  answers 404 itself, with the reason. `IsNoService` is true, and `IsNotFound`
  with it.
- **A name nobody holds.** The registry answers 404. Verisign sends no body
  with it, so the error holds no reason; `IsNotFound` is true all the same,
  and `IsNoService` is not.
- **Asked too often.** rdap.org answers 429 to an address that asks too
  often, with `error code: 1015` as plain text and no word on when to ask
  again. It did so on the fifth lookup within seconds. Code that looks up many
  domains waits a few seconds between them, and asks again later for one that
  was refused.
- **Capitals.** Verisign writes names in capitals (`EXAMPLE.COM`).
  `NameserverNames` lowers them; `Domain.LdhName` is as sent.
- **Thin and thick.** A registry tells its own record. For `.com` that is the
  registrar's name and the day of expiry, not who holds the domain.
- **Members the library has not seen.** The types rest on answers from
  Verisign and Google's registry. A member another registry adds still
  decodes; a member of a different type than those two send fails the lookup.
  A client made with `rdap.WithDebugFile(path)` writes such an answer there
  for the library to learn from.

## In tests

Code that uses the library is tested against its fake, through the real
client:

```go
type registry struct {
	rdap.UnimplementedService
}

func (registry) GetDomain(ctx context.Context, name string) (*rdap.Domain, error) {
	return &rdap.Domain{LdhName: name, Events: rdap.Events{{
		EventAction: "expiration",
		EventDate:   time.Date(2027, 8, 13, 4, 0, 0, 0, time.UTC),
	}}}, nil
}

c := rdaptest.NewClient(t, registry{})
```
