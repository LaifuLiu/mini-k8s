package apiserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LaifuLiu/mini-k8s/internal/model"
)

type fakePodStore struct {
	createErr  error
	createdPod model.Pod
}

func (f *fakePodStore) CreatePod(pod model.Pod) error {
	f.createdPod = pod
	return f.createErr
}

func (f *fakePodStore) GetPod(namespace, name string) (model.Pod, bool) {
	if f.createdPod.Namespace == namespace && f.createdPod.Name == name {
		return model.Pod{}, true
	} else {
		return model.Pod{}, false
	}
}

func (f *fakePodStore) ListPods() []model.Pod {
	return nil
}

func (f *fakePodStore) DeletePod(namespace, name string) error {
	return nil
}

func TestHandleCreatePod(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		body         string
		storeErr     error
		wantStatus   int
		wantResponse *CreatingPodResponse // nil = don't check JSON body
	}{
		{
			name:       "success",
			path:       "/api/v1/namespaces/default/pods",
			body:       `{"name":"nginx"}`,
			wantStatus: http.StatusCreated,
			wantResponse: &CreatingPodResponse{
				Name: "nginx", Namespace: "default", Status: "submitted",
			},
		},
		{
			name:       "body namespace matches path",
			path:       "/api/v1/namespaces/default/pods",
			body:       `{"name":"nginx","namespace":"default"}`,
			wantStatus: http.StatusCreated,
			wantResponse: &CreatingPodResponse{
				Name: "nginx", Namespace: "default", Status: "submitted",
			},
		},
		{
			name:       "invalid JSON",
			path:       "/api/v1/namespaces/default/pods",
			body:       `{not json`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "namespace mismatch",
			path:       "/api/v1/namespaces/default/pods",
			body:       `{"name":"nginx","namespace":"other"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "pod already exists",
			path:       "/api/v1/namespaces/default/pods",
			body:       `{"name":"nginx"}`,
			storeErr:   &model.PodAlreadyExistsError{}, // adjust fields/constructor
			wantStatus: http.StatusConflict,
		},
		{
			name:       "store failure",
			path:       "/api/v1/namespaces/default/pods",
			body:       `{"name":"nginx"}`,
			storeErr:   errors.New("disk on fire"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakePodStore{createErr: tt.storeErr}
			s := NewServer(store) // adjust to your constructor, e.g. NewServer(store)

			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			s.Handler().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %q)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantResponse != nil {
				if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", ct)
				}
				var got CreatingPodResponse
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got != *tt.wantResponse {
					t.Errorf("response = %+v, want %+v", got, *tt.wantResponse)
				}
			}
		})
	}
}

func TestHandleGetPod(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "success",
			path:       "/api/v1/namespaces/default/pods/nginx",
			wantStatus: http.StatusCreated,
		},
		{
			name:       "pod doesn't exist",
			path:       "/api/v1/namespaces/default/pods/busybox",
			wantStatus: http.StatusNotFound,
		},
	}

	store := &fakePodStore{}
	s := NewServer(store)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/namespaces/default/pods", strings.NewReader(`{"name": "nginx"}`))
	rec := httptest.NewRecorder()

	s.Handler().ServeHTTP(rec, req)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, strings.NewReader(""))
			rec := httptest.NewRecorder()

			s.Handler().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %q)", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}

}
