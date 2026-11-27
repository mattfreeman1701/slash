package teststore

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	storepb "github.com/yourselfhosted/slash/proto/gen/store"
	"github.com/yourselfhosted/slash/store"
)

func newAliasTestShortcut(creatorID int32, name string, aliases ...string) *storepb.Shortcut {
	return &storepb.Shortcut{
		CreatorId:  creatorID,
		Name:       name,
		Link:       "https://" + name + ".example",
		Visibility: storepb.Visibility_WORKSPACE,
		Aliases:    aliases,
		OgMetadata: &storepb.OpenGraphMetadata{},
	}
}

func findByKeyword(ctx context.Context, t *testing.T, ts *store.Store, keyword string) *storepb.Shortcut {
	shortcut, err := ts.GetShortcut(ctx, &store.FindShortcut{Name: &keyword})
	require.NoError(t, err)
	return shortcut
}

func TestShortcutAliasLookup(t *testing.T) {
	ctx := context.Background()
	ts := NewTestingStore(ctx, t)
	user, err := createTestingAdminUser(ctx, ts)
	require.NoError(t, err)

	created, err := ts.CreateShortcut(ctx, newAliasTestShortcut(user.ID, "bitwarden", "bw", "pwds"))
	require.NoError(t, err)

	for _, keyword := range []string{"bitwarden", "bw", "pwds"} {
		found := findByKeyword(ctx, t, ts, keyword)
		require.NotNil(t, found, keyword)
		require.Equal(t, created.Id, found.Id, keyword)
		require.Equal(t, []string{"bw", "pwds"}, found.Aliases, keyword)
	}
	require.Nil(t, findByKeyword(ctx, t, ts, "unused"))

	list, err := ts.ListShortcuts(ctx, &store.FindShortcut{})
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, []string{"bw", "pwds"}, list[0].Aliases)
}

func TestShortcutKeywordsAreUnique(t *testing.T) {
	ctx := context.Background()
	ts := NewTestingStore(ctx, t)
	user, err := createTestingAdminUser(ctx, ts)
	require.NoError(t, err)

	_, err = ts.CreateShortcut(ctx, newAliasTestShortcut(user.ID, "first", "one"))
	require.NoError(t, err)
	second, err := ts.CreateShortcut(ctx, newAliasTestShortcut(user.ID, "second", "two"))
	require.NoError(t, err)

	for name, shortcut := range map[string]*storepb.Shortcut{
		"alias is another name":      newAliasTestShortcut(user.ID, "third", "first"),
		"alias is another alias":     newAliasTestShortcut(user.ID, "third", "one"),
		"alias is its own name":      newAliasTestShortcut(user.ID, "third", "third"),
		"alias is repeated":          newAliasTestShortcut(user.ID, "third", "x", "x"),
		"name is an existing alias":  newAliasTestShortcut(user.ID, "one"),
		"one good alias and one bad": newAliasTestShortcut(user.ID, "third", "fresh", "two"),
	} {
		_, err := ts.CreateShortcut(ctx, shortcut)
		require.Error(t, err, name)
	}
	// A refused create leaves nothing behind.
	require.Nil(t, findByKeyword(ctx, t, ts, "third"))
	require.Nil(t, findByKeyword(ctx, t, ts, "fresh"))

	taken := "one"
	_, err = ts.UpdateShortcut(ctx, &store.UpdateShortcut{ID: second.Id, Name: &taken})
	require.Error(t, err)
	// A refused update keeps the old aliases.
	_, err = ts.UpdateShortcut(ctx, &store.UpdateShortcut{ID: second.Id, Aliases: &[]string{"three", "first"}})
	require.Error(t, err)
	require.Equal(t, second.Id, findByKeyword(ctx, t, ts, "two").Id)
	require.Nil(t, findByKeyword(ctx, t, ts, "three"))
}

func TestShortcutAliasUpdateAndDelete(t *testing.T) {
	ctx := context.Background()
	ts := NewTestingStore(ctx, t)
	user, err := createTestingAdminUser(ctx, ts)
	require.NoError(t, err)

	created, err := ts.CreateShortcut(ctx, newAliasTestShortcut(user.ID, "bitwarden", "bw"))
	require.NoError(t, err)

	updated, err := ts.UpdateShortcut(ctx, &store.UpdateShortcut{ID: created.Id, Aliases: &[]string{"pwds", "passwords"}})
	require.NoError(t, err)
	require.Equal(t, []string{"pwds", "passwords"}, updated.Aliases)
	require.Nil(t, findByKeyword(ctx, t, ts, "bw"))

	// Changing something else keeps the aliases.
	link := "https://new.example"
	updated, err = ts.UpdateShortcut(ctx, &store.UpdateShortcut{ID: created.Id, Link: &link})
	require.NoError(t, err)
	require.Equal(t, []string{"pwds", "passwords"}, updated.Aliases)
	require.Equal(t, link, findByKeyword(ctx, t, ts, "pwds").Link)

	// A name and an alias can swap places in one update.
	name := "pwds"
	updated, err = ts.UpdateShortcut(ctx, &store.UpdateShortcut{ID: created.Id, Name: &name, Aliases: &[]string{"bitwarden"}})
	require.NoError(t, err)
	require.Equal(t, "pwds", updated.Name)
	require.Equal(t, []string{"bitwarden"}, updated.Aliases)

	// Applying the fork schema again changes nothing.
	require.NoError(t, ts.Migrate(ctx))
	require.NotNil(t, findByKeyword(ctx, t, ts, "bitwarden"))

	require.NoError(t, ts.DeleteShortcut(ctx, &store.DeleteShortcut{ID: created.Id}))
	require.Nil(t, findByKeyword(ctx, t, ts, "bitwarden"))
	_, err = ts.CreateShortcut(ctx, newAliasTestShortcut(user.ID, "bitwarden"))
	require.NoError(t, err)
}

func TestShortcutAliasesRemovedWithCreator(t *testing.T) {
	ctx := context.Background()
	ts := NewTestingStore(ctx, t)
	user, err := createTestingAdminUser(ctx, ts)
	require.NoError(t, err)
	_, err = ts.CreateShortcut(ctx, newAliasTestShortcut(user.ID, "mine", "also-mine"))
	require.NoError(t, err)

	require.NoError(t, ts.DeleteUser(ctx, &store.DeleteUser{ID: user.ID}))

	// The alias is free again: a left-over row would refuse this name.
	other, err := createTestingAdminUser(ctx, ts)
	require.NoError(t, err)
	_, err = ts.CreateShortcut(ctx, newAliasTestShortcut(other.ID, "also-mine"))
	require.NoError(t, err)
}
