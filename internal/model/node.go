package model

import "time"

type NodeStatus string

const (
    NodeReady    NodeStatus = "Ready"
    NodeNotReady NodeStatus = "NotReady"
)

type NodeResources struct {
    CPUCapacity    int64 `json:"cpu_capacity_millicores"`
    MemoryCapacity int64 `json:"memory_capacity_bytes"`

    CPUAllocated    int64 `json:"cpu_allocated_millicores"`
    MemoryAllocated int64 `json:"memory_allocated_bytes"`
}

type Node struct {
    Name      string     `json:"name"`
    IPAddress string     `json:"ip_address"`
    UID       string     `json:"uid"`
    Status    NodeStatus `json:"status"`

    Resources NodeResources `json:"resources"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
