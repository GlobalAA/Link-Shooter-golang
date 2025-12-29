package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFailedGenerateLink(t *testing.T) {
	short, err := GenerateShortLink("httasdps://examasdple.asdcom/some/long/url")

	assert.Error(t, err)
	assert.Empty(t, short)
}

func TestSuccessfulGenerateLink(t *testing.T) {
	short, err := GenerateShortLink("https://example.com/some/long/url")
	assert.NoError(t, err)
	assert.Len(t, short, 6)
}
