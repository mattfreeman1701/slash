package v1

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/yourselfhosted/slash/store"
)

// cleanAliases drops blanks and repeats, and refuses aliases containing spaces
// or commas, which the web form uses to separate them.
func cleanAliases(aliases []string) ([]string, error) {
	var cleaned []string
	for _, alias := range aliases {
		if strings.ContainsRune(alias, ',') || strings.IndexFunc(alias, unicode.IsSpace) >= 0 {
			return nil, status.Errorf(codes.InvalidArgument, "alias %q must not contain spaces or commas", alias)
		}
		if alias != "" && !slices.Contains(cleaned, alias) {
			cleaned = append(cleaned, alias)
		}
	}
	return cleaned, nil
}

// checkKeywords makes sure no other shortcut uses the name or any alias.
// shortcutID is zero for a shortcut that does not exist yet.
func (s *APIV1Service) checkKeywords(ctx context.Context, shortcutID int32, name string, aliases []string) error {
	if slices.Contains(aliases, name) {
		return status.Errorf(codes.InvalidArgument, "alias %q is the same as the name", name)
	}
	for _, keyword := range append([]string{name}, aliases...) {
		other, err := s.Store.GetShortcut(ctx, &store.FindShortcut{Name: &keyword})
		if err != nil {
			return status.Errorf(codes.Internal, "failed to check keyword: %v", err)
		}
		if other != nil && other.Id != shortcutID {
			return status.Errorf(codes.AlreadyExists, "%q is already used by shortcut %q", keyword, other.Name)
		}
	}
	return nil
}
