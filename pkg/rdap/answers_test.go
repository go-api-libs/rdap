package rdap

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api"
)

// answers is a client of a server that answers every lookup with status,
// contentType and body, and the path each lookup asked for.
func answers(t *testing.T, status int, contentType, body string, opts ...ClientOption) (*Client, *[]string) {
	t.Helper()

	var asked []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.EscapedPath())

		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(append([]ClientOption{WithBaseURL(base), WithHTTPClient(srv.Client())}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}

	return c, &asked
}

// kept is the status of each call the debug file at path holds.
func kept(t *testing.T, path string) []int {
	t.Helper()

	ias, err := cassette.InteractionsReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	codes := make([]int, len(ias))
	for i, ia := range ias {
		codes[i] = ia.Response.StatusCode
	}

	return codes
}

// The two registries recorded disagree on a parameter: Verisign's type is a
// string, Google's a list. A structured value, such as an address, is a list.
func TestVCard(t *testing.T) {
	const in = `["vcard",[` +
		`["fn",{},"text","A Registrar Ltd"],` +
		`["tel",{"type":"voice"},"uri","tel:+1.5550100"],` +
		`["tel",{"type":["voice","work"]},"uri","tel:+1.5550101"],` +
		`["adr",{},"text",["","","1 Main St","Springfield","","",""]]]]`

	var c VCard
	if err := json.Unmarshal([]byte(in), &c, jsonOpts); err != nil {
		t.Fatal(err)
	}

	if got := (&Entity{VcardArray: c}).Name(); got != "A Registrar Ltd" {
		t.Errorf("Name() = %q", got)
	}

	if got := c.Item1[1].Item1.Type; got.String != "voice" || got.String2 != nil {
		t.Errorf("a string type = %+v", got)
	}

	if got := c.Item1[2].Item1.Type; got.String != "" || !slices.Equal(got.String2, []string{"voice", "work"}) {
		t.Errorf("a list type = %+v", got)
	}

	if got := c.Item1[3].Item3.String2; len(got) != 7 || got[2] != "1 Main St" {
		t.Errorf("an address = %q", got)
	}

	out, err := json.Marshal(c, jsonOpts)
	if err != nil {
		t.Fatal(err)
	}

	if string(out) != in {
		t.Errorf("written back:\n got %s\nwant %s", out, in)
	}
}

func TestVCard_refused(t *testing.T) {
	for name, in := range map[string]string{
		"a card that is no list":       `{"fn":"A Registrar Ltd"}`,
		"a card without properties":    `["vcard"]`,
		"a card with a third element":  `["vcard",[],[]]`,
		"a property that is no list":   `["vcard",["fn"]]`,
		"a property without its value": `["vcard",[["fn",{},"text"]]]`,
		"a property with a fifth part": `["vcard",[["fn",{},"text","A","B"]]]`,
		"a value that is a number":     `["vcard",[["fn",{},"text",4]]]`,
		"a list of numbers":            `["vcard",[["fn",{},"text",[4]]]]`,
		"a card cut short":             `["vcard",[["fn",{},"text","A"]`,
	} {
		t.Run(name, func(t *testing.T) {
			var c VCard
			if err := json.Unmarshal([]byte(in), &c, jsonOpts); err == nil {
				t.Errorf("decoded %s as %+v", in, c)
			}
		})
	}
}

// A name of dots must stay a segment of its own, or the lookup is of another path.
func TestGetDomain_path(t *testing.T) {
	for name, want := range map[string]string{
		"example.com": "/domain/example.com",
		"..":          "/domain/%2E%2E",
		".":           "/domain/%2E",
		"a b/c":       "/domain/a%20b%2Fc",
	} {
		c, asked := answers(t, http.StatusOK, "application/rdap+json", `{"ldhName":"EXAMPLE.COM"}`)

		d, err := c.GetDomain(t.Context(), name)
		if err != nil {
			t.Fatalf("GetDomain(%q): %v", name, err)
		}

		if d.LdhName != "EXAMPLE.COM" {
			t.Errorf("GetDomain(%q) = %+v", name, d)
		}

		if !slices.Equal(*asked, []string{want}) {
			t.Errorf("GetDomain(%q) asked for %q, want %q", name, *asked, want)
		}
	}
}

// An answer the specification does not know is an error, and in debug mode is
// kept in the debug file, once however often it comes.
func TestGetDomain_unknownAnswer(t *testing.T) {
	for name, a := range map[string]struct {
		status      int
		contentType string
	}{
		"a status":                     {http.StatusBadGateway, "text/html"},
		"a content type of a 200":      {http.StatusOK, "text/html"},
		"a content type of a 404":      {http.StatusNotFound, "text/html"},
		"a content type of a 429":      {http.StatusTooManyRequests, "application/json"},
		"a status with no body at all": {http.StatusTeapot, ""},
	} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "debug", "rdap.json")
			c, _ := answers(t, a.status, a.contentType, "<html>", WithDebugFile(file))

			for range 2 {
				_, err := c.GetDomain(t.Context(), "example.com")

				e := &api.Error{}
				ok := errors.As(err, &e)
				if !ok || e.StatusCode() != a.status {
					t.Fatalf("GetDomain() = %v, want an error of status %d", err, a.status)
				}
			}

			if got := kept(t, file); !slices.Equal(got, []int{a.status}) {
				t.Errorf("the debug file holds %v, want the one call", got)
			}
		})
	}
}

// Outside debug mode nothing is written, whatever the answer.
func TestGetDomain_unknownAnswerNotKept(t *testing.T) {
	t.Chdir(t.TempDir())

	c, _ := answers(t, http.StatusBadGateway, "text/html", "<html>")

	if _, err := c.GetDomain(t.Context(), "example.com"); err == nil {
		t.Fatal("a 502 is an error")
	}

	if _, err := os.Stat(defaultDebugFile); !os.IsNotExist(err) {
		t.Errorf("%s: %v, want no file", defaultDebugFile, err)
	}
}

// rdap.org's 429 is plain text, which the error carries.
func TestGetDomain_tooManyRequests(t *testing.T) {
	c, _ := answers(t, http.StatusTooManyRequests, "text/plain; charset=UTF-8", "error code: 1015")

	_, err := c.GetDomain(t.Context(), "example.com")

	e := &api.Error{}
	ok := errors.As(err, &e)
	if !ok || e.StatusCode() != http.StatusTooManyRequests || !strings.Contains(err.Error(), "error code: 1015") {
		t.Errorf("GetDomain() = %v, want the 429 with what rdap.org said", err)
	}

	if IsNotFound(err) {
		t.Error("a 429 is not a 404")
	}
}

// WithDebug keeps to the default file and only what it cannot decode;
// WithRecording keeps every call.
func TestDebugAndRecording(t *testing.T) {
	const body = `{"ldhName":"EXAMPLE.COM"}`

	t.Run("debug", func(t *testing.T) {
		t.Chdir(t.TempDir())

		c, _ := answers(t, http.StatusOK, "application/rdap+json", body, WithDebug)
		if _, err := c.GetDomain(t.Context(), "example.com"); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(defaultDebugFile); !os.IsNotExist(err) {
			t.Errorf("%s: %v, want no file for a call that was decoded", defaultDebugFile, err)
		}
	})

	t.Run("recording", func(t *testing.T) {
		t.Chdir(t.TempDir())

		c, _ := answers(t, http.StatusOK, "application/rdap+json", body, WithRecording)

		d, err := c.GetDomain(t.Context(), "example.com")
		if err != nil {
			t.Fatal(err)
		}

		if d.LdhName != "EXAMPLE.COM" {
			t.Errorf("GetDomain() = %+v", d)
		}

		if got := kept(t, defaultDebugFile); !slices.Equal(got, []int{http.StatusOK}) {
			t.Errorf("%s holds %v, want the one call", defaultDebugFile, got)
		}
	})

	t.Run("recording where the file cannot be written", func(t *testing.T) {
		dir := t.TempDir()

		c, _ := answers(t, http.StatusOK, "application/rdap+json", body, WithRecording, WithDebugFile(dir))
		if _, err := c.GetDomain(t.Context(), "example.com"); err == nil {
			t.Error("a call that could not be recorded is an error")
		}
	})
}

// A lookup the server never answers fails as the HTTP client does, in debug mode too.
func TestGetDomain_notSent(t *testing.T) {
	for name, opts := range map[string][]ClientOption{"plain": nil, "debug": {WithDebug}} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.NotFoundHandler())

			base, err := url.Parse(srv.URL)
			if err != nil {
				t.Fatal(err)
			}

			srv.Close()

			c, err := NewClient(append([]ClientOption{WithBaseURL(base)}, opts...)...)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := c.GetDomain(t.Context(), "example.com"); !api.NotSent(err) {
				t.Errorf("GetDomain() = %v, want an error of a request never sent", err)
			}
		})
	}
}
