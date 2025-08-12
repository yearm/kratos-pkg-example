package dto

type GetUserRequest struct {
	Mobile string `form:"mobile" validate:"required"`
}
