package structures

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEscape(t *testing.T) {
	assert.Equal(t, `\e`, EscapeValue(""))
	assert.Equal(t, "", UnescapeValue(`\e`))
	assert.Equal(t, `a\sb`, EscapeValue("a b"))
	assert.Equal(t, `\t\n\r\\`, EscapeValue("\t\n\r\\"))
	assert.Equal(t, `abc\`, UnescapeValue(`abc\`))
}

func TestEscapeRoundTrip(t *testing.T) {
	value := "hello world\twith\nall\rkinds\\of chars"
	assert.Equal(t, value, UnescapeValue(EscapeValue(value)))
}

func TestSplitFields(t *testing.T) {
	assert.Equal(t, []string{"a", "b", "c"}, SplitFields("  a\tb\n c "))
}
