package main

import (
	"errors"
	"fmt"
)

var ErrUnavailable = errors.New("service unavailable")

type Service interface {
	Status() string
}

type Database struct {
	Healthy bool
}

func (d Database) Status() string {
	if d.Healthy {
		return "healthy"
	}
	return "unhealthy"
}

func lookupService(service Service) (string, error) {
	status := service.Status()
	if status != "healthy" {
		return "", fmt.Errorf("status check: %w", ErrUnavailable)
	}
	return status, nil
}

func main() {
	_, err := lookupService(Database{Healthy: false})
	if errors.Is(err, ErrUnavailable) {
		fmt.Println("known error:", err)
	}
	if err == nil {
		fmt.Println("unexpectedly successful")
	}

	result, err := lookupService(Database{Healthy: true})
	fmt.Println(result, err)
}
