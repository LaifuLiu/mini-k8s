package store

import (
	"errors"
	"testing"

	"github.com/LaifuLiu/mini-k8s/internal/model"
)

func TestCreatePod(t *testing.T) {
    s := NewStore()

    pod := model.Pod{
        Namespace: "default",
        Name:      "nginx",
    }

    err := s.CreatePod(pod)
    if err != nil {
        t.Fatalf("CreatePod() unexpected error: %v", err)
    }

    stored, err := s.GetPod("default", "nginx")

    if err != nil {
        t.Fatal("expected pod to exist")
    }

    if stored.Name != "nginx" {
        t.Errorf("expected nginx, got %s", stored.Name)
    }
}

func TestCreateDuplicatePod(t *testing.T) {
    s := NewStore()

    pod := model.Pod{
        Namespace: "default",
        Name:      "nginx",
    }

    if err := s.CreatePod(pod); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    err := s.CreatePod(pod)
    if err == nil {
        t.Fatal("expected duplicate pod error")
    }

    var target *model.PodAlreadyExistsError
    if !errors.As(err, &target) {
        t.Fatalf("expected PodAlreadyExistsError, got %T", err)
    }
}

func TestGetPodNotFound(t *testing.T) {
    s := NewStore()

    _, err := s.GetPod("default", "nginx")

    if err != nil {
        t.Fatal("expected pod not to exist")
    }
}

func TestDeletePod(t *testing.T) {
    s := NewStore()

    pod := model.Pod{
        Namespace: "default",
        Name:      "nginx",
    }

    if err := s.CreatePod(pod); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if err := s.DeletePod("default", "nginx"); err != nil {
        t.Fatalf("DeletePod() unexpected error: %v", err)
    }

    _, err := s.GetPod("default", "nginx")

    if err != nil {
        t.Fatal("expected pod to be deleted")
    }
}

func TestDeletePodNotFound(t *testing.T) {
    s := NewStore()

    err := s.DeletePod("default", "nginx")

    if err == nil {
        t.Fatal("expected PodNotFoundError")
    }

    var target *model.PodNotFoundError
    if !errors.As(err, &target) {
        t.Fatalf("expected PodNotFoundError, got %T", err)
    }
}

func TestPodIsolation(t *testing.T) {
    s := NewStore()

    pod := model.Pod{
        Namespace: "default",
        Name:      "nginx",
        Spec: model.PodSpec{
            Containers: []model.Container{
                {
                    Name:    "nginx",
                    Command: []string{"nginx"},
                    Env: map[string]string{
                        "ENV": "production",
                    },
                },
            },
        },
    }

    if err := s.CreatePod(pod); err != nil {
        t.Fatal(err)
    }

    // Modify the original object.
    pod.Spec.Containers[0].Command[0] = "modified"
    pod.Spec.Containers[0].Env["ENV"] = "modified"

    stored, err := s.GetPod("default", "nginx")
    if err != nil {
        t.Fatal("pod not found")
    }

    container := stored.Spec.Containers[0]

    if container.Command[0] != "nginx" {
        t.Error("stored Command was unexpectedly modified")
    }

    if container.Env["ENV"] != "production" {
        t.Error("stored Env was unexpectedly modified")
    }
}