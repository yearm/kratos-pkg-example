// NOTE: https://github.com/google/wire/issues/106
//go:generate go run github.com/google/wire/cmd/wire

//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"
	kratospkg "github.com/yearm/kratos-pkg"
	"github.com/yearm/kratos-pkg-example/internal/biz"
	"github.com/yearm/kratos-pkg-example/internal/controller"
	"github.com/yearm/kratos-pkg-example/internal/router"
	"github.com/yearm/kratos-pkg-example/internal/server"
	"github.com/yearm/kratos-pkg-example/internal/service"
	"github.com/yearm/kratos-pkg/registry"
)

// wireApp init kratos application.
func initApp() (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		router.ProviderSet,
		controller.ProviderSet,
		service.ProviderSet,
		biz.ProviderSet,
		//dao.ProviderSet,
		NewKratosOptions,
		kratospkg.NewApp,
	))
}

func NewKratosOptions() ([]kratos.Option, error) {
	reg, err := registry.NewKubeRegistry()
	if err != nil {
		return nil, err
	}
	return []kratos.Option{
		kratos.Registrar(reg),
	}, nil
}
