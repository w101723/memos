package api

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/usememos/memos/internal/profile"
	"github.com/usememos/memos/store"
)

func TestConvertUserFromStoreAvatarURLUnderBasePath(t *testing.T) {
	const avatarDataURI = "data:image/png;base64,iVBORw0KGgo="
	user := &store.User{
		ID:        1,
		Username:  "alice",
		Nickname:  "Alice",
		AvatarURL: avatarDataURI,
		Role:      store.RoleUser,
		RowStatus: store.Normal,
	}

	tests := []struct {
		name     string
		profile  *profile.Profile
		expected string
	}{
		{name: "root", profile: &profile.Profile{}, expected: "/file/users/alice/avatar"},
		{name: "mounted", profile: &profile.Profile{BasePath: "/tools/notes"}, expected: "/tools/notes/file/users/alice/avatar"},
		{name: "no profile", profile: nil, expected: "/file/users/alice/avatar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &APIService{Profile: tt.profile}
			converted := service.convertUserFromStore(user, user)
			require.Equal(t, tt.expected, converted.AvatarUrl)
		})
	}

	t.Run("external avatar URL is untouched", func(t *testing.T) {
		external := *user
		external.AvatarURL = "https://cdn.example.com/alice.png"
		service := &APIService{Profile: &profile.Profile{BasePath: "/tools/notes"}}
		require.Equal(t, external.AvatarURL, service.convertUserFromStore(&external, &external).AvatarUrl)
	})
}
