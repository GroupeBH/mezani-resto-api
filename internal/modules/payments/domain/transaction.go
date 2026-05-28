package domain

const StatusProcessing = "processing"

type Transaction struct {
	ID      string
	Status  string
	Message string
}
