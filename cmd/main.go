package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "mock/internal/storage"
	"mock/pkg/logger"
)

func main() {
	logger := logger.NewLogger("main")

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGINT)

	for {
		select {
		case <-ch:
			return
		default:
			time.Sleep(20 * time.Second)
			logger.Info("WORKING")
		}
	}
}
