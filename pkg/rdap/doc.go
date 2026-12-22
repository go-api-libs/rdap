// Package rdap looks a domain up in its registry over RDAP, the Registration Data Access Protocol: when it expires,
// who it is registered with, and its nameservers. It is generated from api/openapi.json, takes no key, and asks
// rdap.org, which sends each lookup on to the registry of the domain's ending.
package rdap
