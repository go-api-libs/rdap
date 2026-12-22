// This file is written by hand, not by the generator.

package rdap

import (
	"errors"
	"flag"
	"io/fs"
	"os"
	"testing"
	"time"
)

// recordings is the file the calls are recorded to, from this package's directory.
const recordings = "../../api/interactions.json"

// pause is how long the test waits between lookups. rdap.org answers 429 to
// an address that asks too often: it did so on the fifth lookup of a run that
// did not wait.
const pause = 2 * time.Second

// record has TestRecord ask the registries: make record sets it. RDAP takes
// no key, so nothing else keeps an ordinary test run off the network.
var record = flag.Bool("record", false, "record each call the library makes to "+recordings)

func TestRecord(t *testing.T) {
	if !*record {
		t.Skip("-record is not set")
	}

	// each run starts afresh, so that the file holds each call once, as this run answered it
	if err := os.Remove(recordings); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}

	c, err := NewClient(WithRecording, WithDebugFile(recordings))
	if err != nil {
		t.Fatal(err)
	}

	// A reserved name and a registrar's at Verisign, which answers for .com,
	// and one at Google's registry, which answers for .dev with members of
	// its own. None names a person.
	for _, name := range []string{"example.com", "google.com", "get.dev"} {
		d, err := c.GetDomain(t.Context(), name)

		time.Sleep(pause)

		if err != nil {
			t.Errorf("%s: %v", name, err)

			continue
		}

		if _, ok := d.Expires(); !ok {
			t.Errorf("%s: no day it expires", name)
		}

		if d.Registrar() == "" {
			t.Errorf("%s: no registrar", name)
		}

		if len(d.NameserverNames()) == 0 {
			t.Errorf("%s: no nameservers", name)
		}
	}

	// A name nobody holds: Verisign answers 404 with the content type of a body
	// and no body. The generated replay expects the typed error of every
	// recorded 404, which an empty body cannot give, so this is asked by a
	// client that does not record. TestNobodyHolds keeps the answer.
	plain, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := plain.GetDomain(t.Context(), "a-name-nobody-holds-zzqx-314159.com"); !IsNotFound(err) || IsNoService(err) {
		t.Errorf("a name nobody holds: %v", err)
	}

	time.Sleep(pause)

	// An ending without an RDAP service: rdap.org answers 404 itself, saying why.
	if _, err := c.GetDomain(t.Context(), "denic.de"); !IsNoService(err) {
		t.Errorf("an ending without a service: %v", err)
	}
}
