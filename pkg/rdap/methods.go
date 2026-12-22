package rdap

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-api-libs/api"
)

// The names RFC 9083 gives what the helpers look for.
const (
	actionExpiration = "expiration"
	roleRegistrar    = "registrar"
	propertyName     = "fn"
)

// IsNotFound reports whether err is the registry's 404: nobody holds the
// domain, or its ending has no RDAP service.
func IsNotFound(err error) bool {
	var e *api.Error

	return errors.As(err, &e) && e.StatusCode() == http.StatusNotFound
}

// Expires returns when the domain's registration runs out, and whether the
// registry says.
func (d *Domain) Expires() (time.Time, bool) {
	for _, e := range d.Events {
		if e.EventAction == actionExpiration && !e.EventDate.IsZero() {
			return e.EventDate, true
		}
	}

	return time.Time{}, false
}

// Registrar returns the name of the domain's registrar, or "" where the
// registry gives none.
func (d *Domain) Registrar() string {
	for _, e := range d.Entities {
		if slices.Contains(e.Roles, roleRegistrar) {
			return e.Name()
		}
	}

	return ""
}

// NameserverNames returns the names of the domain's nameservers in lower
// case, in the registry's order.
func (d *Domain) NameserverNames() []string {
	names := make([]string, 0, len(d.Nameservers))

	for _, ns := range d.Nameservers {
		if ns.LdhName != "" {
			names = append(names, strings.ToLower(ns.LdhName))
		}
	}

	return names
}

// Name returns the entity's name, the property fn of its card, or "" where
// the card has none.
func (e *Entity) Name() string {
	for _, p := range e.VcardArray.Item1 {
		if p.Item0 == propertyName {
			return p.Item3.String
		}
	}

	return ""
}
