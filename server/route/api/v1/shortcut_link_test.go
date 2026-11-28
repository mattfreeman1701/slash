package v1

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddMissingScheme(t *testing.T) {
	added := []string{
		"example.com",
		"www.example.co.uk/news",
		"Example.COM/Path?q=1#top",
		"example.com?q=1",
		"host.lan:8080/admin",
		"10.0.5.10",
		"10.0.5.10:5231/s/ha",
		"example.com/redirect?to=http://other.example",
	}
	for _, link := range added {
		require.Equal(t, "https://"+link, addMissingScheme(link), link)
	}
	require.Equal(t, "https://example.com", addMissingScheme("  example.com "))

	unchanged := []string{
		"",
		"https://example.com",
		"http://pi.hole/admin",
		"ftp://example.com/file",
		"mailto:someone@example.com",
		"someone@example.com",
		"obsidian://open?vault=notes",
		"/s/other",
		"just some text",
		"see example.com for details",
		"example.com/two words",
		"localhost:3000",
		"nas",
		"1.2.3",
		"999.1.1.1",
		"version 2.0",
		"-bad.example.com",
	}
	for _, link := range unchanged {
		require.Equal(t, link, addMissingScheme(link), link)
	}
}
