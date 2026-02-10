package request

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHost(t *testing.T) {
	t.Run("it should trim trailing slash", func(t *testing.T) {
		h := MustHost("https://api.pandium.com/")
		assert.Equal(t, "https://api.pandium.com", h.String())
	})

	t.Run("it should not mutate if no trailing slash", func(t *testing.T) {
		h := MustHost("https://api.pandium.com")
		assert.Equal(t, "https://api.pandium.com", h.String())
	})

	t.Run("it should panic if empty string", func(t *testing.T) {
		require.Panics(t, func() {
			_ = MustHost("")
		})
	})

	t.Run("it should append a path to a host", func(t *testing.T) {
		h := MustHost("https://api.pandium.com").WithStringPath("tenants", "abc", "123", "xyz")
		assert.Equal(t, "https://api.pandium.com/tenants/abc/123/xyz", h)
	})
}

func TestResource(t *testing.T) {
	t.Run("it should add leading slash", func(t *testing.T) {
		r := MustResource("v1")
		assert.Equal(t, "/v1", r.String())
	})

	t.Run("it should remove trailing slash if already has leading slash", func(t *testing.T) {
		r := MustResource("/v1/")
		assert.Equal(t, "/v1", r.String())
	})

	t.Run("it should add leading slash and remove trailing slash",
		func(t *testing.T) {
			r := MustResource("v1/")
			assert.Equal(t, "/v1", r.String())
		},
	)

	t.Run("it panics if empty string", func(t *testing.T) {
		require.Panics(t, func() {
			_ = MustResource("")
		})
	})

	t.Run("it should root path with id", func(t *testing.T) {
		r := MustResource("/v1/resources")
		with := r.WithId(123)
		assert.Equal(t, "/v1/resources/123", with.String())
	})

	t.Run("it should create a root path with a segment and value", func(t *testing.T) {
		p := NewPath(MustResource("/v1"))
		p.WithSegment("users", "123")
		assert.Equal(t, "/v1/users/123", p.Value)
	})

	t.Run("it should append a segment with no values", func(t *testing.T) {
		p := NewPath(MustResource("/v1"))
		p.WithSegment("users")
		assert.Equal(t, "/v1/users", p.Value)
	})

	t.Run("it should create a URL from a path", func(t *testing.T) {
		host := MustHost("https://api.pandium.com")
		p := NewPath(MustResource("/v1")).WithSegment("users", "123")

		u, err := host.Combine(p)
		require.NoError(t, err)

		assert.Equal(t, "https", u.Scheme)
		assert.Equal(t, "api.pandium.com", u.Host)
		assert.Equal(t, "/v1/users/123", u.Path)
		assert.Empty(t, u.RawQuery)
	})

	t.Run("it should create a URL from a path with query params", func(t *testing.T) {
		host := MustHost("https://api.pandium.com")
		p := NewPath(MustResource("/v1")).
			WithSegment("users", "123").
			WithQueryParam("name", "John").
			WithQueryParam("role", "admin")

		u, err := host.Combine(p)
		require.NoError(t, err)

		q := u.Query()
		assert.Equal(t, "John", q.Get("name"))
		assert.Equal(t, "admin", q.Get("role"))
	})

	t.Run("it should combine paths where segments diverge", func(t *testing.T) {
		p1 := NewPath(MustResource("/v1")).
			WithSegment("users", "123").
			WithQueryParam("name", "John").
			WithQueryParam("role", "admin")

		p2 := NewPath(MustResource("/v1")).
			WithSegment("users", "123").
			WithSegment("another", "thing").
			WithQueryParam("abc", "xyz")

		p3 := p1.Combine(p2)

		assert.NotNil(t, p3)
		assert.Equal(t, "/v1/users/123/another/thing?abc=xyz&name=John&role=admin", p3.Render())
	})

	t.Run("it should append p2 to p1 if no matching segments", func(t *testing.T) {
		p1 := NewPath(MustResource("/v1")).
			WithSegment("users", "123").
			WithQueryParam("name", "John").
			WithQueryParam("role", "admin")

		p2 := NewPath(MustResource("/v2")).
			WithSegment("users", "123").
			WithSegment("another", "thing").
			WithQueryParam("abc", "xyz")

		p3 := p1.Combine(p2)

		assert.NotNil(t, p3)
		assert.Equal(
			t,
			"/v1/users/123/v2/users/123/another/thing?abc=xyz&name=John&role=admin",
			p3.Render(),
		)
	})

	t.Run("it should take p2 if p1 nil when combining paths", func(t *testing.T) {
		p2 := NewPath(MustResource("/v1")).
			WithSegment("users", "123").
			WithSegment("another", "thing").
			WithQueryParam("abc", "xyz")

		var p1 *Path
		p3 := p1.Combine(p2)

		assert.NotNil(t, p3)
		assert.Equal(t, "/v1/users/123/another/thing?abc=xyz", p3.Render())
	})
}
