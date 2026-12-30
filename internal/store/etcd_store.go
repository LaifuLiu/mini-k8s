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
const nodePrefix = "/registry/nodes/"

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


func (s *EtcdStore) ListPods(namespace string) ([]model.Pod, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	prefix := podPrefix + namespace + "/"
	res, err := s.client.Get(ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return []model.Pod{}, fmt.Errorf("list pods under namespace %s: %w", namespace, err)
	}

	podList := make([]model.Pod, 0)

	for _, val := range res.Kvs {
		var pod model.Pod

		if err := json.Unmarshal(val.Value, &pod); err != nil {
			return nil, fmt.Errorf("decode pod at key %s: %w", string(val.Key), err)
		}

		podList = append(podList, pod)
	}

	return podList, nil
}

func (s *EtcdStore) DeletePod(namespace, name string) error {
	key := podPrefix + podKey(namespace, name)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := s.client.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("delete pod %s/%s: %w", namespace, name, err)
	}

	if res.Deleted == 0 {
		return &model.PodNotFoundError{Namespace: namespace, Name: name}
	}

	return nil
}

func (s *EtcdStore) CreateNode(node model.Node) error {
	key := nodePrefix + node.Name

	serializedNode, err := json.Marshal(node)

	if err != nil {
		return fmt.Errorf("marshal node %s: %w", node.Name, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	txn := s.client.Txn(ctx).If(
    clientv3.Compare(clientv3.CreateRevision(key), "=", 0),
	).Then(
			clientv3.OpPut(key, string(serializedNode)),
	)

	txnRes, err := txn.Commit()

	if err != nil { 
		return fmt.Errorf("create node %s: %w", node.Name, err)
	}

	if !txnRes.Succeeded {
		return &model.NodeAlreadyExistsError{Name: node.Name}
	}

	return nil
}
func (s *EtcdStore) GetNode() {}
func (s *EtcdStore) ListNodes() {}
func (s *EtcdStore) UpdateNode() {}
func (s *EtcdStore) DeleteNode() {}


func podKey(namespace, name string) string {
    return namespace + "/" + name
}
