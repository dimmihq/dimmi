package resources

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/models"
)

func TestMemberAvatar(t *testing.T) {
	t.Parallel()

	t.Run("prefers the picture the teammate uploaded", func(t *testing.T) {
		t.Parallel()
		path := "avatars/u1.png"

		got := memberAvatar(models.User{Email: "ada@example.com", AvatarPath: &path})

		require.NotNil(t, got)
		assert.Equal(t, "/avatars/u1.png", *got)
	})

	t.Run("falls back to the Gravatar of the address, without the address", func(t *testing.T) {
		t.Parallel()

		got := memberAvatar(models.User{Email: "  Ada@Example.com "})

		require.NotNil(t, got)
		// The SHA-256 of "ada@example.com", as Gravatar hashes a trimmed, lowercased address.
		assert.Equal(t, "https://gravatar.com/avatar/b5fc85e55755f9e0d030a10ab4429b6b2944855f9a0d60077fe832becbc41d72?d=404&s=72", *got)
		assert.NotContains(t, *got, "example.com")
	})

	t.Run("shows no picture for a deleted account", func(t *testing.T) {
		t.Parallel()
		gone := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

		assert.Nil(t, memberAvatar(models.User{Email: "ada@example.com", DeletedAt: &gone}))
	})
}
