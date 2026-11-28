package v1

import (
	"regexp"
	"strings"
)

var (
	// A domain name ending in letters, with an optional port and path.
	bareDomainLink = regexp.MustCompile(`^(?i)([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}(:[0-9]{1,5})?([/?#]\S*)?$`)
	// An IPv4 address, with an optional port and path.
	bareIPv4Link = regexp.MustCompile(`^((25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])\.){3}(25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])(:[0-9]{1,5})?([/?#]\S*)?$`)
)

// addMissingScheme adds https:// to a web address typed without it, because
// only links with a scheme redirect. Anything else, such as plain text, an
// email address or a link that has a scheme, is returned unchanged.
func addMissingScheme(link string) string {
	trimmed := strings.TrimSpace(link)
	if bareDomainLink.MatchString(trimmed) || bareIPv4Link.MatchString(trimmed) {
		return "https://" + trimmed
	}
	return link
}
