package stringo_test

import (
	"testing"

	"github.com/sitnikovik/stringo"
	"github.com/stretchr/testify/assert"
)

// TestByteSize checks the byte count independently of rune boundaries.
func TestByteSize(t *testing.T) {
	t.Parallel()
	t.Run("empty string", func(t *testing.T) {
		t.Parallel()
		assert.Equal(
			t,
			0,
			stringo.ByteSize(""),
		)
	})
	t.Run("ASCII including a zero byte", func(t *testing.T) {
		t.Parallel()
		assert.Equal(
			t,
			3,
			stringo.ByteSize("a\x00b"),
		)
	})
	t.Run("multibyte UTF-8", func(t *testing.T) {
		t.Parallel()
		assert.Equal(
			t,
			9,
			stringo.ByteSize("é界🌍"),
		)
	})
	t.Run("invalid UTF-8", func(t *testing.T) {
		t.Parallel()
		assert.Equal(
			t,
			2,
			stringo.ByteSize("\xffa"),
		)
	})
}
