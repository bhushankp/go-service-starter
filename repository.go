package main

type HealthRepository interface {
	GetStatus() string
}

type InMemoryHealthRepository struct{}

func (r *InMemoryHealthRepository) GetStatus() string {
	return "healthy"
}
