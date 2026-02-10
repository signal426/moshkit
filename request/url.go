package request

import (
	"fmt"
	"net/url"
	"strings"
)

// Host represents a resource host (e.g., "https://api.pandium.com")
type Host string

// MustHost creates a new Host and ensures a trailing slash is removed
// e.g., "https://api.test.com/" -> "https://api.test.com"
func MustHost(host string) Host {
	return Host(fmtHost(host))
}

func (h Host) String() string {
	return string(h)
}

// WithStringPath appends the supplied raw path to the host
// and returns the result as a string
func (h Host) WithStringPath(path string, values ...string) string {
	return h.String() + fmtPath(path, values...)
}

// Combine combines the supplied path with the current host
// for a complete URL object.
func (h Host) Combine(path *Path) (*url.URL, error) {
	toParse := h.String()
	if path != nil {
		toParse = fmt.Sprintf("%s%s", toParse, path.Render())
	}
	return url.Parse(toParse)
}

// Resource represents a root path for a given resource
type Resource string

// MustResource creates a new PathRoot and ensures a leading slash is added
// and a trailing slash is removed
// e.g., "/v1/" -> "/v1"
func MustResource(root string) Resource {
	return Resource(fmtPath(root))
}

func (r Resource) String() string {
	return string(r)
}

// WithId returns a PathRoot with the given id appended
func (r Resource) WithId(id int) Resource {
	return Resource(fmt.Sprintf("%s/%d", r, id))
}

// AsPath converts a PathRoot to a Path
func (r Resource) AsPath() *Path {
	return NewPath(r)
}

// Path represents a resource path with
// segments and query parameters
type Path struct {
	Value      string
	Parameters PathQuery
}

// Creates a new path with the given parameters
func NewPath(root Resource) *Path {
	rp := &Path{
		Value:      root.String(),
		Parameters: NewPathQuery(5),
	}
	return rp
}

// Render renders the path string
func (p Path) Render() string {
	if len(p.Parameters) == 0 {
		return p.Value
	}
	return p.Value + "?" + p.Parameters.Encode()
}

// WithSegment appends a segment to the path with optional values
// i.e., "/v1" => WithSegment(users, "123") => "/v1/users/123"
func (p *Path) WithSegment(segment string, values ...string) *Path {
	p.Value += fmtPath(segment, values...)
	return p
}

// WithQueryParam appends a query parameter to the path
// i.e., "/v1/users/123" => WithQueryParam("name", "John") => "/v1/users/123?name=John"
func (p *Path) WithQueryParam(key, value string) *Path {
	p.Parameters.Set(key, value)
	return p
}

// WithQueryParams appends query parameters to the path
// i.e., "/v1/users/123" => WithQueryParams(NewPathQuery().Set("name", "John")) => "/v1/users/123?name=John"
func (p *Path) WithQueryParams(params PathQuery) *Path {
	p.Parameters.Merge(params)
	return p
}

// Combine appends the supplied path to the current path and merges its
// query string parameters. It merges where p2 elements diverge from p1.
func (p1 *Path) Combine(p2 *Path) *Path {

	if p1 == nil && p2 != nil {
		p1 = &Path{
			Parameters: NewPathQuery(p2.Parameters.Len()),
		}
		p1.Value = p2.Value
		p1.Parameters.Merge(p2.Parameters)
		return p1
	}

	if p2 == nil {
		return nil
	}

	spl1 := strings.Split(p1.Value, "/")
	spl2 := strings.Split(p2.Value, "/")

	divAt := min(len(spl1), len(spl2))
	for i := 0; i < divAt; i++ {
		if spl1[i] != spl2[i] {
			// end at i for slice expression
			divAt = i
			break
		}
	}

	p1.Value += fmtPath(strings.Join(spl2[divAt:], "/"))
	p1.Parameters.Merge(p2.Parameters)

	return p1
}

// fmtPath ensures the supplied path segment
// can be safely appended to a URL
func fmtPath(path string, values ...string) string {
	path = appendable(path)
	if len(values) > 0 {
		for _, value := range values {
			path += appendable(value)
		}
	}
	return path
}

// fmtHost ensures the supplied host
// can be safely formatted with a path leader
func fmtHost(host string) string {
	if host[len(host)-1] == '/' {
		return host[:len(host)-1]
	}
	return host
}

// appendable ensures the supplied path segment
// can be safely appended to a URL by adding a leading slash if necessary
// and removing any trailing slashes
func appendable(path string) string {
	if path[0] != '/' {
		path = "/" + path
	}
	if path[len(path)-1] == '/' {
		return path[:len(path)-1]
	}
	return path
}
