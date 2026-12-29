package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LaifuLiu/mini-k8s/internal/apiserver"
	"github.com/LaifuLiu/mini-k8s/internal/store"
	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	// 1. Create etcd client
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("failed to connect to etcd: %v", err)
	}
	defer client.Close()

	// 2. Initialize storage and API server
	podStore := store.NewEtcdStore(client)
	handler := apiserver.NewServer(podStore).Handler()

	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	// 3. Listen for OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	// 4. Start HTTP server in a goroutine
	serverErr := make(chan error, 1)

	go func() {
		fmt.Println("MiniK8s API Server starting on :8080")
		serverErr <- server.ListenAndServe()
	}()

	// 5. Wait for either a shutdown signal or server failure
	select {
	case sig := <-sigChan:
		fmt.Println("Received signal:", sig)

	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server failed: %v", err)
		}
		return
	}

	// 6. Gracefully shut down HTTP server
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	fmt.Println("Shutting down HTTP server...")

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		// 7. Force-close remaining connections if graceful shutdown fails
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Forced shutdown failed: %v", closeErr)
		}
	}

	fmt.Println("MiniK8s API Server stopped")
}
