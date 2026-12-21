package main

import (
	"flag"
	"fmt"
	"os"

	"smallgo/server/config"
	"smallgo/server/daemon"
	"smallgo/server/server"

	// Blank-import apps so their init() registers routes with the app registry.
	// Add your own apps here.
	_ "smallgo/server/contract"
)

func main() {
	// 交互式 setup 与后台守护子命令（app-setup 规范）；不带子命令时保持原有前台启动。
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "setup":
			if err := daemon.RunSetup(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "配置失败：", err)
				os.Exit(1)
			}
			return
		case "start", "stop", "restart", "status":
			configPath := daemon.DefaultConfigPath()
			var err error
			switch os.Args[1] {
			case "start":
				fs := flag.NewFlagSet("start", flag.ContinueOnError)
				open := fs.Bool("open", false, "启动后打开浏览器")
				if parseErr := fs.Parse(os.Args[2:]); parseErr != nil {
					if parseErr == flag.ErrHelp {
						return
					}
					err = parseErr
				} else {
					err = daemon.Start(configPath, *open)
				}
			case "stop":
				err = daemon.Stop(configPath)
			case "restart":
				err = daemon.Restart(configPath)
			case "status":
				err = daemon.Status(configPath)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "操作失败：", err)
				os.Exit(1)
			}
			return
		}
	}
	// Local .env files are a development convenience only: values already
	// supplied by Docker, fnOS or the process environment always take priority.
	config.LoadDotEnv(".env", "server/.env")
	config.Parse()
	server.Start()
}
