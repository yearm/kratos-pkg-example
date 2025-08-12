package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/yearm/kratos-pkg-example/internal/model/dto"
	"github.com/yearm/kratos-pkg-example/internal/service"
	"github.com/yearm/kratos-pkg/ecodes"
	"github.com/yearm/kratos-pkg/xgrpc/status"
	"github.com/yearm/kratos-pkg/xhttp/api"
	"github.com/yearm/kratos-pkg/xhttp/xgin"
	userv1 "github.com/yearm/protobuf/gen/user/v1"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{userService: userService}
}

func (u *UserController) GetUser(ctx *gin.Context) {
	req := new(dto.GetUserRequest)
	if err := ctx.ShouldBindQuery(req); err != nil {
		xgin.Render(ctx, api.NewError(ctx, ecodes.InvalidArgument, err))
		return
	}
	userResp, err := u.userService.GetUser(ctx, &userv1.GetUserRequest{
		Mobile: req.Mobile,
	})
	if err != nil {
		errorDetail := status.FromErrorDetail(ctx, err)
		xgin.Render(ctx, api.NewError(ctx, errorDetail.Code, err))
		return
	}
	xgin.Render(ctx, api.NewSuccess(ctx, map[string]interface{}{
		"id":         userResp.GetUser().GetId(),
		"mobile":     userResp.GetUser().GetMobile(),
		"nick_name":  userResp.GetUser().GetNickName(),
		"avatar_url": userResp.GetUser().GetAvatarUrl(),
		"gender":     userResp.GetUser().GetGender(),
		"status":     userResp.GetUser().GetStatus(),
	}))
	return
}
