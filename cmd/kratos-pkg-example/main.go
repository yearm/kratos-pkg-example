package main

import (
	kconfig "github.com/go-kratos/kratos/v2/config"
	"github.com/samber/lo"
	"github.com/yearm/kratos-pkg/config"
	"github.com/yearm/kratos-pkg/config/source/file"
	"github.com/yearm/kratos-pkg/config/source/nacos"
	"github.com/yearm/kratos-pkg/env"
	"github.com/yearm/kratos-pkg/logger"
	"github.com/yearm/kratos-pkg/trace"
)

const (
	serviceName    = "kratos-pkg-example"
	serviceVersion = "v1.0.0"
)

func init() {
	env.Init(serviceName, serviceVersion, map[string]string{})
}

func main() {
	// config init
	cleanup, err := config.Load([]kconfig.Source{
		lo.Must(nacos.NewConfigSourceFormFile("./config/nacos.yaml")),
		file.NewConfigSourceIfExists("./config/local.yaml"),
	})
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// logger init
	cleanup, err = logger.Init(logger.Aliyun, logger.Zap)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// trace init
	err = trace.Init()
	if err != nil {
		panic(err)
	}

	// app init
	app, cleanup, err := initApp()
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// run app
	if err = app.Run(); err != nil {
		panic(err)
	}
}
