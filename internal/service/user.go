package service

import (
	"context"

	"github.com/yearm/kratos-pkg-example/internal/biz"
	"github.com/yearm/kratos-pkg/xgrpc/status"
	userv1 "github.com/yearm/protobuf/gen/user/v1"
)

type UserService struct {
	userUseCase *biz.UserUseCase
}

func NewUserService(userUseCase *biz.UserUseCase) *UserService {
	return &UserService{userUseCase: userUseCase}
}

// GetUser 查询用户信息
func (u *UserService) GetUser(ctx context.Context, in *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	user, err := u.userUseCase.GetUser(ctx, in)
	if err != nil {
		return nil, status.WrapError(ctx, err)
	}
	return &userv1.GetUserResponse{User: user}, nil
}
