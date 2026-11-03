package mapper

import (
	"account/internal/model"
	repoModel "account/internal/repository/model"
)

func UserToRepoUser(user model.User) repoModel.User {
	return repoModel.User{
		ID:         user.ID,
		Login:      user.Login,
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
		Balance:    user.Balance,
		IsDeleted:  user.IsDeleted,
		CreatedAt:  user.CreatedAt,
		UpdatedAt:  user.UpdatedAt,
	}
}

func RepoUserToUser(user repoModel.User) model.User {
	return model.User{
		ID:         user.ID,
		Login:      user.Login,
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
		Balance:    user.Balance,
		IsDeleted:  user.IsDeleted,
		CreatedAt:  user.CreatedAt,
		UpdatedAt:  user.UpdatedAt,
	}
}

func RepoUsersToUsers(users []repoModel.User) []model.User {
	result := make([]model.User, len(users))

	for i, user := range users {
		result[i] = RepoUserToUser(user)
	}

	return result
}

func UpdateUserToRepoUser(user model.UpdateUser) repoModel.User {
	return repoModel.User{
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
		Balance:    user.Balance,
	}
}

func CreateUserToRepoUser(user model.CreateUser) repoModel.User {
	return repoModel.User{
		Login:      user.Login,
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
		Balance:    user.Balance,
	}
}
