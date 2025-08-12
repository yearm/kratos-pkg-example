package biz

import (
	"context"

	userv1 "github.com/yearm/protobuf/gen/user/v1"
)

type UserUseCase struct{}

func NewUserUseCase() *UserUseCase {
	return &UserUseCase{}
}

func (u *UserUseCase) GetUser(ctx context.Context, in *userv1.GetUserRequest) (*userv1.User, error) {
	// TODO: query db
	return nil, nil
}
