package mapper

import (
	"auth/internal/model"
	authpb "github.com/kalnynsh/ms_contracts/auth/go"
)

func PbRegisterToRegisterModel(user *authpb.RegisterRequest) model.Register {
	return model.Register{
		Login:    user.Login,
		Email:    user.Email,
		Password: user.Password,
	}
}

func PbLoginToLoginModel(user *authpb.LoginRequest) model.Login {
	return model.Login{
		LoginOrEmail: user.LoginOrEmail,
		Password:     user.Password,
	}
}
