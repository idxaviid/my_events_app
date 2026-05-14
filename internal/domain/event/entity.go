package event

type Event struct {
	ID          int    `json:"id"`
	OwnerID     int    `json:"ownerId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Location    string `json:"location"`
}
