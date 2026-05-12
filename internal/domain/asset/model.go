package asset

import "time"

type Asset struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Quantity  int       `json:"quantity"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (a *Asset) Validate() error {
	if a.Name == "" || a.Category == "" || a.Quantity < 0 || a.Price < 0 {
		return ErrInvalidAsset
	}
	return nil
}
