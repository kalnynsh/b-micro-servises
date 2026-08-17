package mapper

import (
	"auth/internal/model"
	repositoryModel "auth/internal/repository/model"
)

func UserToRepoUser (user model.User) (repositoryModel.User) {
	return repositoryModel.User{
		ID: user.ID,
		Login: user.Login,
		Email: user.Email,
		PasswordHash: user.PasswordHash,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func RepoUserToUser(user repositoryModel.User) model.User {
	return model.User{
		ID: user.ID,
		Login: user.Login,
		Email: user.Email,
		PasswordHash: user.PasswordHash,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func RefreshTokenToRepoRefresh(refreshToken model.RefreshToken) repositoryModel.RefreshToken {
	return repositoryModel.RefreshToken{
		ID: refreshToken.ID,
		UserID: refreshToken.UserID,
		Token: refreshToken.Token,
		ExpiresAt: refreshToken.ExpiresAt,
		RevokedAt: *refreshToken.RevokedAt,
		CreatedAt: refreshToken.CreatedAt,
	}
}

func RepoRefreshTokenToRefresh(refreshToken repositoryModel.RefreshToken) model.RefreshToken {
	return model.RefreshToken{
		ID: refreshToken.ID,
		UserID: refreshToken.UserID,
		Token: refreshToken.Token,
		ExpiresAt: refreshToken.ExpiresAt,
		RevokedAt: &refreshToken.RevokedAt,
		CreatedAt: refreshToken.CreatedAt,
	}
}