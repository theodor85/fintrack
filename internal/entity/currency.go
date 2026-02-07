package entity

import "time"

// Currency represents a currency used in the system
type Currency struct {
	ID            int64     `db:"id"`
	Code          string    `db:"code"`
	Name          string    `db:"name"`
	Symbol        string    `db:"symbol"`
	DecimalPlaces int       `db:"decimal_places"`
	CreatedAt     time.Time `db:"created_at"`
}
