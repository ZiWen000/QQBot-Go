package main

import (
	"flag"
	"fmt"

	"qqbot/internal/config"
	"qqbot/internal/handler"
	"qqbot/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/qqbot-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	fmt.Println("[main] config loaded, file =", *configFile)

	serverCtx := svc.NewServiceContext(c)
	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	handler.RegisterHandlers(server, serverCtx)
	fmt.Printf("[main] starting server at %s:%d\n", c.Host, c.Port)
	server.Start()
}
