package payments

const StatusProcessing = "processing"

type Transaction struct {
	ID              string
	EstablishmentID string
	Status          string
	Message         string
}
