package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/cloudwego/eino-ext/devops"

	"video2md/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 必须在 Workflow Compile 之前调用
	if err := devops.Init(ctx); err != nil {
		log.Fatalf("init eino dev server: %v", err)
	}

	// 内部会 Compile，并注册 video2md_main_workflow
	if _, err := app.BuildWorkflow(); err != nil {
		log.Fatalf("build workflow: %v", err)
	}

	log.Println("Eino Dev listening on 127.0.0.1:52538")
	<-ctx.Done()
}
