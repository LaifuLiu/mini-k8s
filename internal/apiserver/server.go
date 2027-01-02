package apiserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/LaifuLiu/mini-k8s/internal/model"
)

type PodStore interface {
	CreatePod(pod model.Pod) error
	GetPod(namespace, name string) (model.Pod, error)
	ListPods(namespace string) ([]model.Pod, error)
	DeletePod(namespace, name string) error
}

type NodeStore interface {
	CreateNode(node model.Node) error
	GetNode(name string) (model.Node, error)
	ListNodes() ([]model.Node, error)
	UpdateNode(node model.Node) error
	DeleteNode(name string) error
}

type Store interface {
	PodStore
	NodeStore
}

type CreatingPodResponse struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
}

type Server struct {
	store Store
}

func NewServer(store Store) *Server {
	return &Server{
		store: store,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/namespaces/{namespace}/pods", s.handleCreatePod)
	mux.HandleFunc("GET /api/v1/namespaces/{namespace}/pods", s.handleListPods)
	mux.HandleFunc("GET /api/v1/namespaces/{namespace}/pods/{name}", s.handleGetPod)
	mux.HandleFunc("DELETE /api/v1/namespaces/{namespace}/pods/{name}", s.handleDeletePod)

	mux.HandleFunc("POST /api/v1/nodes", s.handleCreateNode) // create node
	mux.HandleFunc("GET /api/v1/nodes", s.handleListNodes) // list nodes
	mux.HandleFunc("GET /api/v1/nodes/{name}", s.handleGetNode) // get node
	mux.HandleFunc("PUT /api/v1/nodes/{name}", s.handleUpdateNode) // update node
	mux.HandleFunc("DELETE /api/v1/nodes/{name}", s.handleDeleteNode) // delete node

	return mux
}

func (s *Server) handleCreatePod(
	w http.ResponseWriter,
	r *http.Request,
) {
	var pod model.Pod

	if err := json.NewDecoder(r.Body).Decode(&pod); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	namespace := r.PathValue("namespace")

	if pod.Namespace != "" && pod.Namespace != namespace {
		http.Error(w, "namespace mismatch", http.StatusBadRequest)
		return
	}

	pod.Namespace = namespace

	err := s.store.CreatePod(pod)

	if err != nil {
		var target *model.PodAlreadyExistsError

		if errors.As(err, &target) {
			http.Error(
				w,
				"pod already exists",
				http.StatusConflict,
			)
			return
		}

		http.Error(
			w,
			"failed to create pod",
			http.StatusInternalServerError,
		)
		return
	}

	res := CreatingPodResponse{
		Name:      pod.Name,
		Namespace: pod.Namespace,
		Status:    "submitted",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(res); err != nil {
		// The response may already have been partially written.
		// Log the error rather than attempting another HTTP response.
		log.Printf("failed to encode create pod response: %v", err)
	}
}

func (s *Server) handleListPods(w http.ResponseWriter, r *http.Request) {
	namespace := r.PathValue("namespace")

	pods, err := s.store.ListPods(namespace)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(pods); err != nil {
		// The response may already have been partially written.
		// Log the error rather than attempting another HTTP response.
		log.Printf("failed to encode list pod response: %v", err)
	}
}

func (s *Server) handleGetPod(w http.ResponseWriter, r *http.Request) {
	namespace := r.PathValue("namespace")
	name := r.PathValue("name")

	pod, err := s.store.GetPod(namespace, name)

	if err != nil {
		http.Error(w, "pod doesn't exist", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(pod); err != nil {
		log.Printf("failed to encode get pod response: %v", err)
	}
}

func (s *Server) handleDeletePod(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	namespace := r.PathValue("namespace")

	if _, err := s.store.GetPod(namespace, name); err != nil {
		http.Error(w, "pod not found", http.StatusNotFound)
		return
	}

	if error := s.store.DeletePod(namespace, name); error != nil {
		http.Error(w, error.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var node model.Node

	if err := json.NewDecoder(r.Body).Decode(&node); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if node.Name == "" {
		http.Error(w, "node name is required", http.StatusBadRequest)
		return
	}

	if node.UID == "" {
		http.Error(w, "node UID is required", http.StatusBadRequest)
		return
	}

	node.Status = model.NodeNotReady
	now := time.Now()
	node.CreatedAt = now
	node.UpdatedAt = now

	err := s.store.CreateNode(node)

	if err != nil {
		var target *model.NodeAlreadyExistsError

		if errors.As(err, &target) {
			http.Error(w, "node already exists", http.StatusConflict)
			return
		}

		http.Error(w, "failed to create node", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(node); err != nil {
    log.Printf("failed to encode node response: %v", err)
	}
}

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.store.ListNodes()
	
	
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(nodes); err != nil {
		// The response may already have been partially written.
		// Log the error rather than attempting another HTTP response.
		log.Printf("failed to encode list nodes response: %v", err)
	}
}

func (s *Server) handleGetNode(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	node, err := s.store.GetNode(name)

	if err != nil {
		var target *model.NodeNotFoundError

		if errors.As(err, &target) {
			http.Error(w, fmt.Sprintf("node %s doesn't exist", name), http.StatusNotFound)
			return
		}

		http.Error(w, fmt.Sprintf("get node %s: %v", name, err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(node); err != nil {
		log.Printf("failed to encode get node response: %v", err)
	}
}

func (s *Server) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	var node model.Node

	if err := json.NewDecoder(r.Body).Decode(&node); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if node.Name == "" {
		http.Error(w, "node name is required", http.StatusBadRequest)
		return
	}

	if node.UID == "" {
		http.Error(w, "node UID is required", http.StatusBadRequest)
		return
	}

	name := r.PathValue("name")

	if node.Name != name {
			http.Error(w, "node name does not match URL", http.StatusBadRequest)
			return
	}

	node.UpdatedAt = time.Now()

	err := s.store.UpdateNode(node)

	if err != nil {
		var target *model.NodeNotFoundError

		if errors.As(err, &target) {
			http.Error(w, fmt.Sprintf("node %s not found", node.Name), http.StatusNotFound)
			return
		}

		http.Error(w, "failed to update node", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(node); err != nil {
    log.Printf("failed to encode node response: %v", err)
	}
}

func (s *Server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	
	err := s.store.DeleteNode(name)

	if err != nil {
		var target *model.NodeNotFoundError

		if errors.As(err, &target) {
			http.Error(w, fmt.Sprintf("node %s not found", name), http.StatusNotFound)
			return
		}

		http.Error(w, "failed to delete node", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}