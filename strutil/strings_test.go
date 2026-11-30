package strutil_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/viardex/viardex-go-libs/strutil"
)

func TestFirstNonEmpty(t *testing.T) {
	assert.Equal(t, "second", strutil.FirstNonEmpty("", "second", "third"))
	assert.Equal(t, "second", strutil.FirstNonEmpty("   ", " second "))
	assert.Equal(t, "", strutil.FirstNonEmpty())
	assert.Equal(t, "", strutil.FirstNonEmpty("", " \t "))
}

func TestTruncate(t *testing.T) {
	assert.Equal(t, "Hell...", strutil.Truncate("Hello World", 7))
	assert.Equal(t, "Hello", strutil.Truncate("Hello", 10))
	assert.Equal(t, "Hi", strutil.Truncate("Hi", 2))
	assert.Equal(t, "", strutil.Truncate("Hello", 0))
}

func TestIsDigits(t *testing.T) {
	assert.True(t, strutil.IsDigits("1234", 4))
	assert.False(t, strutil.IsDigits("12a4", 4))
	assert.False(t, strutil.IsDigits("123", 4))
	assert.False(t, strutil.IsDigits("1234", 0))
}
