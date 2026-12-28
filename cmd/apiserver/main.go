package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"

	"github.com/LaifuLiu/mini-k8s/internal/apiserver"
	"github.com/LaifuLiu/mini-k8s/internal/store"
)

func main() {
	client, err := clientv3.New(clientv3.Config{
    Endpoints:   []string{"localhost:2379"},
    DialTimeout: 5 * time.Second,
	})
	if err != nil {
			log.Fatalf("failed to connect to etcd: %v", err)
	}
	defer client.Close()

	store := store.NewEtcdStore(client)
	mux := apiserver.NewServer(store).Handler()

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("MiniK8s API Server starting on :8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
