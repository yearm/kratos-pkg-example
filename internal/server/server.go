package server

import (
	"github.com/gin-gonic/gin"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/yearm/kratos-pkg-example/internal/conf"
	"github.com/yearm/kratos-pkg-example/internal/service"
	"github.com/yearm/kratos-pkg/xgrpc"
	"github.com/yearm/kratos-pkg/xhttp"
	userv1 "github.com/yearm/protobuf/gen/user/v1"
)

type InnerHandle gin.Engine

func NewServers(
	outHandle *gin.Engine,
	innerHandle *InnerHandle,
	userServiceServer *service.UserService,
) ([]transport.Server, error) {
	srv1, err := xgrpc.NewGRPCServer(grpc.Middleware(xgrpc.DefaultServerMiddlewares...))
	if err != nil {
		return nil, err
	}
	userv1.RegisterUserServiceServer(srv1, userServiceServer)

	srv2, err := xhttp.NewHTTPServer(outHandle)
	if err != nil {
		return nil, err
	}
	srv3, err := xhttp.NewHTTPServerByConfigKey((*gin.Engine)(innerHandle), conf.ServerInnerHTTPConfigKey)
	if err != nil {
		return nil, err
	}
	srv4, err := xhttp.NewMonitorHTTPServer()
	if err != nil {
		return nil, err
	}
	return []transport.Server{srv1, srv2, srv3, srv4}, nil
}
