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