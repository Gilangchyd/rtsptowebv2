package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/deepch/RTSPtoWeb/internal/app"
	"github.com/sirupsen/logrus"
)

func main() {
	app.Log.WithFields(logrus.Fields{
		"module": "main",
		"func":   "main",
	}).Info("Server CORE start")

	// Start servers in goroutines
	go app.HTTPAPIServer()
	go app.RTSPServer()
	go app.Storage.StreamChannelRunAll()

	// Handle graceful shutdown
	signalChanel := make(chan os.Signal, 1)
	done := make(chan bool, 1)
	signal.Notify(signalChanel, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-signalChanel
		app.Log.WithFields(logrus.Fields{
			"module": "main",
			"func":   "main",
		}).Info("Server receive signal: ", sig)
		done <- true
	}()

	app.Log.WithFields(logrus.Fields{
		"module": "main",
		"func":   "main",
	}).Info("Server start success, waiting for signals...")

	<-done

	// Cleanup
	app.Storage.StopAll()
	
	// Wait a bit for connections to close
	time.Sleep(2 * time.Second)
	
	app.Log.WithFields(logrus.Fields{
		"module": "main",
		"func":   "main",
	}).Info("Server stopped gracefully")
}
