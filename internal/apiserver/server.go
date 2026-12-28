package apiserver

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/LaifuLiu/mini-k8s/internal/model"
)

type PodStore interface {
	CreatePod(pod model.Pod) error
	GetPod(namespace, name string) (model.Pod, error)
	ListPods(namespace string) ([]model.Pod, error)
	DeletePod(namespace, name string) error
}

type CreatingPodResponse struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
}

type Server struct {
	store PodStore
}

func NewServer(store PodStore) *Server {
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
		http.Error(w, "pod doen't exist", http.StatusNotFound)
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
