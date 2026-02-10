package request

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathQuery(t *testing.T) {
	t.Run("it should calculate number of query params", func(t *testing.T) {
		q := NewPathQuery(4)
		assert.Equal(t, 0, q.Len())

		q.Set("a", "1")
		assert.Equal(t, 1, q.Len())
		assert.Equal(t, "1", q["a"])

		// overwrite
		q.Set("a", "2")
		assert.Equal(t, 1, q.Len())
		assert.Equal(t, "2", q["a"])
	})

	t.Run("it should merge query params", func(t *testing.T) {
		q := NewPathQuery(4)
		q.Set("a", "1")
		q.Set("b", "2")

		other := NewPathQuery(2)
		other.Set("b", "999")
		other.Set("c", "3")

		q.Merge(other)

		assert.Equal(t, 3, q.Len())
		assert.Equal(t, "1", q["a"])
		assert.Equal(t, "999", q["b"])
		assert.Equal(t, "3", q["c"])
	})

	// t.Run("it should merge query params on URL", func(t *testing.T) {
	// 	u, err := url.Parse("https://example.com/v1/users?name=Old&keep=1")
	// 	require.NoError(t, err)

	// 	q := NewPathQuery(2).
	// 		Set("name", "New").
	// 		Set("added", "2")

	// 	parsed := u.Query()
	// 	assert.Equal(t, "New", parsed.Get("name"))
	// 	assert.Equal(t, "1", parsed.Get("keep"))
	// 	assert.Equal(t, "2", parsed.Get("added"))
	// })

	// t.Run("it should url-encode values", func(t *testing.T) {
	// 	u, err := url.Parse("https://example.com/v1")
	// 	require.NoError(t, err)

	// 	q := NewPathQuery(1).Set("q", "hello world")
	// 	require.NoError(t, q.EncodeInto(u))

	// 	assert.Equal(t, "hello world", u.Query().Get("q"))
	// 	assert.NotEmpty(t, u.RawQuery)
	// })
}
