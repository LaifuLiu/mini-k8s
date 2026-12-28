package store

import (
	"sync"

	"github.com/LaifuLiu/mini-k8s/internal/model"
)

type Store struct {
    pods map[string]model.Pod
		mu sync.RWMutex
}

func NewStore() *Store {
		return &Store{
			pods: make(map[string]model.Pod),
		}
}

func (s *Store) CreatePod(pod model.Pod) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		key := podKey(pod.Namespace, pod.Name)
		if _, exists := s.pods[key]; exists {
			return &model.PodAlreadyExistsError{Namespace: pod.Namespace, Name: pod.Name}
		}
		s.pods[key] = clonePod(pod)
		return nil
}

func (s *Store) GetPod(namespace, name string) (model.Pod, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()
		key := podKey(namespace, name)
		pod, exists := s.pods[key]
		if !exists {
			return model.Pod{}, &model.PodNotFoundError{Namespace: namespace, Name: name}
		}
		return clonePod(pod), nil
}

func (s *Store) ListPods(namespace string) ([]model.Pod, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()
		pods := make([]model.Pod, 0, len(s.pods))
		for _, pod := range s.pods {
			if pod.Namespace == namespace {
				pods = append(pods, clonePod(pod))
			}
		}
		return pods, nil
}

func (s *Store) DeletePod(namespace, name string) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		key := podKey(namespace, name)
		if _, exists := s.pods[key]; !exists {
			return &model.PodNotFoundError{Namespace: namespace, Name: name}
		}
		delete(s.pods, key)
		return nil
}

func podKey(namespace, name string) string {
    return namespace + "/" + name
}

func clonePod(pod model.Pod) model.Pod {
    cloned := pod

    cloned.Spec.Containers = append(
        []model.Container(nil),
        pod.Spec.Containers...,
    )

    for i, container := range pod.Spec.Containers {
        if container.Command != nil {
            cloned.Spec.Containers[i].Command =
                append([]string(nil), container.Command...)
        }

        if container.Args != nil {
            cloned.Spec.Containers[i].Args =
                append([]string(nil), container.Args...)
        }

        if container.Env != nil {
            cloned.Spec.Containers[i].Env = make(map[string]string)

            for k, v := range container.Env {
                cloned.Spec.Containers[i].Env[k] = v
            }
        }
    }

    return cloned
}