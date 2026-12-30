package model

import "time"

type Container struct {
    Name      string            `json:"name"`
    Image     string            `json:"image"`
    Command   []string          `json:"command,omitempty"`
    Args      []string          `json:"args,omitempty"`
    Env       map[string]string `json:"env,omitempty"`
    Resources ResourceRequirements `json:"resources"`
}

type ResourceRequirements struct {
    CPU    int64 `json:"cpu_millicores"`
    Memory int64 `json:"memory_bytes"`
}

type PodSpec struct {
    Containers []Container `json:"containers"`
    NodeName   string      `json:"node_name,omitempty"`
}

type PodPhase string

const (
    PodPending   PodPhase = "Pending"
    PodRunning   PodPhase = "Running"
    PodSucceeded PodPhase = "Succeeded"
    PodFailed    PodPhase = "Failed"
    PodUnknown   PodPhase = "Unknown"
)

type PodStatus struct {
    Phase PodPhase `json:"phase"`
}

type Pod struct {
    Name      string    `json:"name"`
    Namespace string    `json:"namespace"`
    UID       string    `json:"uid"`
    Spec      PodSpec   `json:"spec"`
    Status    PodStatus `json:"status"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
