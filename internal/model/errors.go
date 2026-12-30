package model

import "fmt"

type PodNotFoundError struct {
    Namespace string
    Name      string
}

func (e *PodNotFoundError) Error() string {
    return fmt.Sprintf(
        "pod %s/%s not found",
        e.Namespace,
        e.Name,
    )
}

type PodAlreadyExistsError struct {
		Namespace string
		Name      string
}	

func (e *PodAlreadyExistsError) Error() string {
		return fmt.Sprintf(
				"pod %s/%s already exists",
				e.Namespace,
				e.Name,
		)
}

type NodeAlreadyExistsError struct {
	Name string
}

func (e *NodeAlreadyExistsError) Error() string {
	return fmt.Sprintf(
			"node %s already exists",
			e.Name,
	)
}

type NodeNotFoundError struct {
    Name string
}

func (e *NodeNotFoundError) Error() string {
	return fmt.Sprintf(
			"pod %s not found",
			e.Name,
	)
}