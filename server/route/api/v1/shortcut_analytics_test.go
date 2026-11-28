package v1

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1pb "github.com/yourselfhosted/slash/proto/gen/api/v1"
	storepb "github.com/yourselfhosted/slash/proto/gen/store"
	"github.com/yourselfhosted/slash/server/profile"
	"github.com/yourselfhosted/slash/server/service/license"
	"github.com/yourselfhosted/slash/store"
	teststore "github.com/yourselfhosted/slash/store/test"
)

func TestShortcutAnalyticsAreForCreatorAndAdmin(t *testing.T) {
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
	createUser := func(email string, role store.Role) *store.User {
		user, err := testingStore.CreateUser(ctx, &store.User{
			Email:        email,
			Nickname:     email,
			PasswordHash: "unused",
			Role:         role,
		})
		require.NoError(t, err)
		return user
	}
	owner := createUser("owner@example.com", store.RoleUser)
	stranger := createUser("stranger@example.com", store.RoleUser)
	admin := createUser("admin@example.com", store.RoleAdmin)

	shortcut, err := testingStore.CreateShortcut(ctx, &storepb.Shortcut{
		CreatorId:  owner.ID,
		Name:       "mine",
		Link:       "https://example.com",
		Visibility: storepb.Visibility_PUBLIC,
		OgMetadata: &storepb.OpenGraphMetadata{},
	})
	require.NoError(t, err)

	read := func(ctx context.Context) error {
		_, err := service.GetShortcutAnalytics(ctx, &v1pb.GetShortcutAnalyticsRequest{Id: shortcut.Id})
		return err
	}
	as := func(user *store.User) context.Context {
		return context.WithValue(ctx, userIDContextKey, user.ID)
	}

	require.NoError(t, read(as(owner)))
	require.NoError(t, read(as(admin)))
	require.Equal(t, codes.PermissionDenied, status.Code(read(as(stranger))))
	require.Equal(t, codes.PermissionDenied, status.Code(read(ctx)))
}
