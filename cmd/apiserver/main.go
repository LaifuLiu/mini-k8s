package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/LaifuLiu/mini-k8s/internal/apiserver"
	"github.com/LaifuLiu/mini-k8s/internal/store"
)

func main() {
	store := store.NewStore()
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
