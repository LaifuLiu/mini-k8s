package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"

	"github.com/LaifuLiu/mini-k8s/internal/model"
)

const podPrefix = "/registry/pods/"

type EtcdStore struct {
	client *clientv3.Client
}

func NewEtcdStore(client *clientv3.Client) *EtcdStore {
	return &EtcdStore{client: client}
}

func (s *EtcdStore) CreatePod(pod model.Pod) error {
	key := podPrefix + podKey(pod.Namespace, pod.Name)

	serializedPod, err := json.Marshal(pod)

	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	txn := s.client.Txn(ctx).If(
    clientv3.Compare(clientv3.CreateRevision(key), "=", 0),
	).Then(
			clientv3.OpPut(key, string(serializedPod)),
	)

	txnRes, err := txn.Commit()

	if err != nil { 
		return err
	}

	if !txnRes.Succeeded {
		return &model.PodAlreadyExistsError{Namespace: pod.Namespace, Name: pod.Name}
	}

	return nil
}

func (s *EtcdStore) GetPod(namespace, name string) (model.Pod, error) {
	key := podPrefix + podKey(namespace, name)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	res, err := s.client.Get(ctx, key)
	if err != nil {
		return model.Pod{}, fmt.Errorf("get pod %s/%s: %w", namespace, name, err)
	}

	if len(res.Kvs) == 0 {
		return model.Pod{}, &model.PodNotFoundError{Namespace: namespace, Name: name}
	}

	var pod model.Pod

	if err := json.Unmarshal(res.Kvs[0].Value, &pod); err != nil {
		return model.Pod{}, fmt.Errorf("decode pod %s/%s: %w", namespace, name, err)
	}

	return pod, nil
}
