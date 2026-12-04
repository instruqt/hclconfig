package hclconfig

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.instruqt.com/hclconfig/test_fixtures/structs"
)

func TestParseReturnsErrorForNonStringMapValue(t *testing.T) {
	absoluteFolderPath, err := filepath.Abs("./test_fixtures/maps/non_string_value.hcl")
	require.NoError(t, err)

	p := setupParser(t)

	_, err = p.ParseFile(absoluteFolderPath)
	require.ErrorContains(t, err, "unable to decode body")
	require.ErrorContains(t, err, `element "USER_CODE"`)
	require.ErrorContains(t, err, "string required")
}

func TestParseKeepsEveryKeyWhenMapValuesAreStrings(t *testing.T) {
	absoluteFolderPath, err := filepath.Abs("./test_fixtures/maps/string_values.hcl")
	require.NoError(t, err)

	p := setupParser(t)

	c, err := p.ParseFile(absoluteFolderPath)
	require.NoError(t, err)

	r, err := c.FindResource("resource.container.consul")
	require.NoError(t, err)

	require.Equal(t, map[string]string{
		"GREETING":  "hello",
		"USER_CODE": "abc123",
		"FAREWELL":  "goodbye",
	}, r.(*structs.Container).Env)
}

func TestParseAcceptsReferenceAsMapValue(t *testing.T) {
	absoluteFolderPath, err := filepath.Abs("./test_fixtures/maps/reference_value.hcl")
	require.NoError(t, err)

	p := setupParser(t)

	c, err := p.ParseFile(absoluteFolderPath)
	require.NoError(t, err)

	r, err := c.FindResource("resource.container.consul")
	require.NoError(t, err)

	require.Equal(t, map[string]string{
		"GREETING": "hello",
		"BASE":     "base",
	}, r.(*structs.Container).Env)
}
