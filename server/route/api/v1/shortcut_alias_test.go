package v1

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	v1pb "github.com/yourselfhosted/slash/proto/gen/api/v1"
	"github.com/yourselfhosted/slash/server/profile"
	"github.com/yourselfhosted/slash/server/service/license"
	"github.com/yourselfhosted/slash/store"
	teststore "github.com/yourselfhosted/slash/store/test"
)

func TestShortcutAliasAPI(t *testing.T) {
	ctx := context.Background()
	testingStore := teststore.NewTestingStore(ctx, t)
	t.Cleanup(func() {
		require.NoError(t, testingStore.Close())
	})
	service := &APIV1Service{
		Secret:         "test-secret",
		Store:          testingStore,
		LicenseService: license.NewLicenseService(&profile.Profile{}, testingStore),
	}
	signIn := func(email string) context.Context {
		user, err := testingStore.CreateUser(ctx, &store.User{
			Email:        email,
			Nickname:     email,
			PasswordHash: "unused",
			Role:         store.RoleUser,
		})
		require.NoError(t, err)
		return context.WithValue(ctx, userIDContextKey, user.ID)
	}
	owner, stranger := signIn("owner@example.com"), signIn("stranger@example.com")
	create := func(name string, visibility v1pb.Visibility, aliases ...string) (*v1pb.Shortcut, error) {
		return service.CreateShortcut(owner, &v1pb.CreateShortcutRequest{Shortcut: &v1pb.Shortcut{
			Name:       name,
			Link:       "https://" + name + ".example",
			Visibility: visibility,
			Aliases:    aliases,
		}})
	}
	setAliases := func(ctx context.Context, id int32, aliases ...string) (*v1pb.Shortcut, error) {
		return service.UpdateShortcut(ctx, &v1pb.UpdateShortcutRequest{
			Shortcut:   &v1pb.Shortcut{Id: id, Aliases: aliases},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"aliases"}},
		})
	}

	// Blanks and repeats are dropped.
	private, err := create("bitwarden", v1pb.Visibility_WORKSPACE, "bw", "", "bw", "pwds")
	require.NoError(t, err)
	require.Equal(t, []string{"bw", "pwds"}, private.Aliases)
	_, err = create("calendar", v1pb.Visibility_PUBLIC, "cal")
	require.NoError(t, err)

	byAlias, err := service.GetShortcutByName(owner, &v1pb.GetShortcutByNameRequest{Name: "pwds"})
	require.NoError(t, err)
	require.Equal(t, private.Id, byAlias.Id)

	// Aliases follow the shortcut's visibility.
	_, err = service.GetShortcutByName(ctx, &v1pb.GetShortcutByNameRequest{Name: "pwds"})
	require.Equal(t, codes.PermissionDenied, status.Code(err))
	_, err = service.GetShortcutByName(ctx, &v1pb.GetShortcutByNameRequest{Name: "cal"})
	require.NoError(t, err)

	_, err = create("other", v1pb.Visibility_PUBLIC, "bw")
	require.Equal(t, codes.AlreadyExists, status.Code(err))
	require.ErrorContains(t, err, "bitwarden")
	_, err = create("cal", v1pb.Visibility_PUBLIC)
	require.Equal(t, codes.AlreadyExists, status.Code(err))
	_, err = create("other", v1pb.Visibility_PUBLIC, "two words")
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = create("other", v1pb.Visibility_PUBLIC, "one,two")
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = create("other", v1pb.Visibility_PUBLIC, "other")
	require.Equal(t, codes.InvalidArgument, status.Code(err))

	_, err = setAliases(stranger, private.Id, "mine-now")
	require.Equal(t, codes.PermissionDenied, status.Code(err))
	_, err = setAliases(owner, private.Id, "bw", "calendar")
	require.Equal(t, codes.AlreadyExists, status.Code(err))
	_, err = service.UpdateShortcut(owner, &v1pb.UpdateShortcutRequest{
		Shortcut:   &v1pb.Shortcut{Id: private.Id, Name: "pwds"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.Equal(t, codes.InvalidArgument, status.Code(err))

	updated, err := setAliases(owner, private.Id, "bw", "passwords")
	require.NoError(t, err)
	require.Equal(t, []string{"bw", "passwords"}, updated.Aliases)
	cleared, err := setAliases(owner, private.Id)
	require.NoError(t, err)
	require.Empty(t, cleared.Aliases)

	// A web address saved without a scheme gains https://, on create and update.
	bare, err := service.CreateShortcut(owner, &v1pb.CreateShortcutRequest{Shortcut: &v1pb.Shortcut{
		Name:       "bare",
		Link:       "example.com/page",
		Visibility: v1pb.Visibility_PUBLIC,
	}})
	require.NoError(t, err)
	require.Equal(t, "https://example.com/page", bare.Link)
	relinked, err := service.UpdateShortcut(owner, &v1pb.UpdateShortcutRequest{
		Shortcut:   &v1pb.Shortcut{Id: bare.Id, Link: "10.0.5.10:8080"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"link"}},
	})
	require.NoError(t, err)
	require.Equal(t, "https://10.0.5.10:8080", relinked.Link)
}
