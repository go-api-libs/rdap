package rdap

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/go-api-libs/api"
)

func card(name string) VCard {
	return VCard{Item0: "vcard", Item1: VCardPropertyList{
		{Item0: "version", Item2: "text", Item3: VCardText{String: "4.0"}},
		{Item0: propertyName, Item2: "text", Item3: VCardText{String: name}},
	}}
}

func TestDomain(t *testing.T) {
	due := time.Date(2027, 8, 13, 4, 0, 0, 0, time.UTC)
	d := &Domain{
		Events: Events{
			{EventAction: "registration", EventDate: due.AddDate(-30, 0, 0)},
			{EventAction: actionExpiration, EventDate: due},
		},
		Entities: Entities{
			{Roles: []string{"abuse"}, VcardArray: card("Somebody Else")},
			{Roles: []string{roleRegistrar}, VcardArray: card("A Registrar Ltd")},
		},
		Nameservers: Nameservers{{LdhName: "NS1.EXAMPLE.NET"}, {}, {LdhName: "ns2.example.net"}},
	}

	if got, ok := d.Expires(); !ok || !got.Equal(due) {
		t.Errorf("Expires() = %v, %v", got, ok)
	}

	if got := d.Registrar(); got != "A Registrar Ltd" {
		t.Errorf("Registrar() = %q", got)
	}

	if got, want := d.NameserverNames(), []string{"ns1.example.net", "ns2.example.net"}; !slices.Equal(got, want) {
		t.Errorf("NameserverNames() = %q, want %q", got, want)
	}
}

func TestDomain_saysNothing(t *testing.T) {
	d := &Domain{
		Events:   Events{{EventAction: actionExpiration}},
		Entities: Entities{{Roles: []string{roleRegistrar}}},
	}

	if got, ok := d.Expires(); ok {
		t.Errorf("Expires() = %v, true", got)
	}

	if got := d.Registrar(); got != "" {
		t.Errorf("Registrar() = %q", got)
	}

	if got := (&Domain{}).Registrar(); got != "" {
		t.Errorf("Registrar() of an empty domain = %q", got)
	}

	if got := d.NameserverNames(); len(got) != 0 {
		t.Errorf("NameserverNames() = %q", got)
	}
}

func TestIsNotFound(t *testing.T) {
	answered := func(status int) error {
		return api.NewErrStatusCode(&http.Response{StatusCode: status, Request: &http.Request{}})
	}

	if !IsNotFound(answered(http.StatusNotFound)) {
		t.Error("a 404 is not found")
	}

	if IsNotFound(answered(http.StatusTooManyRequests)) {
		t.Error("a 429 is not a 404")
	}

	if IsNotFound(errors.New("no route to host")) {
		t.Error("an error that is no answer is not a 404")
	}
}

func TestIsNoService(t *testing.T) {
	answered := func(status int, reason string) error {
		return api.NewErrCustom(&http.Response{StatusCode: status, Request: &http.Request{}}, &Error{Title: reason})
	}

	if !IsNoService(answered(http.StatusNotFound, "No RDAP service is available for this resource")) {
		t.Error("rdap.org's own 404 says there is no service")
	}

	if IsNoService(answered(http.StatusNotFound, "Object not found")) {
		t.Error("a registry's 404 is not rdap.org's")
	}

	if IsNoService(answered(http.StatusBadRequest, "No RDAP service is available for this resource")) {
		t.Error("a 400 is not a 404")
	}

	if IsNoService(api.NewErrStatusCode(&http.Response{StatusCode: http.StatusNotFound, Request: &http.Request{}})) {
		t.Error("a 404 with no reason is not rdap.org's")
	}
}

func TestError(t *testing.T) {
	if got := (&Error{Title: "No RDAP service is available for this resource"}).Error(); got != "rdap: No RDAP service is available for this resource" {
		t.Error(got)
	}

	if got := (&Error{}).Error(); got != "rdap: the registry gave no reason" {
		t.Error(got)
	}
}

// Verisign answers for a name nobody holds as this server does: 404, the
// content type of a body, and no body.
func TestNobodyHolds(t *testing.T) {
	t.Chdir(t.TempDir())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rdap+json")
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(WithBaseURL(base), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.GetDomain(t.Context(), "nobody-holds-this.com")
	if !IsNotFound(err) {
		t.Errorf("GetDomain() = %v, want the registry's 404", err)
	}

	if IsNoService(err) {
		t.Error("a registry's 404 is not rdap.org's")
	}
}
