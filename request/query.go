package request

import (
	"maps"
	"net/url"
)

// PathQuery represents a set of query parameters for a URL path.
type PathQuery map[string]string

func NewPathQuery(initCap int) PathQuery {
	return make(PathQuery, initCap)
}

// The number of query parameters in the PathQuery.
func (p PathQuery) Len() int {
	return len(p)
}

// Get retrieves the value of a query parameter.
func (p PathQuery) Get(key string) string {
	if p == nil {
		return ""
	}
	return p[key]
}

// Set sets the value of a query parameter. If the parameter already exists, its value is overwritten.
func (p PathQuery) Set(key string, value string) PathQuery {
	if p == nil {
		p = make(PathQuery)
	}
	p[key] = value
	return p
}

// Merge merges the contents of another PathQuery into the current one.
func (p PathQuery) Merge(other PathQuery) PathQuery {
	if p == nil {
		p = make(PathQuery)
	}
	maps.Copy(p, other)
	return p
}

// EncodeInto encodes the PathQuery into the given URL.
func (p PathQuery) Encode() string {
	if p == nil {
		return ""
	}
	qp := url.Values{}
	for key, value := range p {
		qp.Set(key, value)
	}
	return qp.Encode()
}
