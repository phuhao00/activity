// Package main - 分布式游戏活动节点主程序
// Author: Activity Node Team
// Created: 2024

package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"activity-node/internal/server"
)

func main() {
	log.Println("Starting Activity Node Server...")

	// 初始化服务器
	srv := server.NewServer()

	// 启动服务器
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	if err := srv.Shutdown(); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
	log.Println("Server stopped")
}