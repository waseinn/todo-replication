package domain

import "time"

type Todo struct {
	ID          uint64     `db:"id,omitempty"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	Status      string     `db:"status"`
	Deadline    *time.Time `db:"deadline"`
	CreatedDate time.Time  `db:"created_date"`
	UpdatedDate time.Time  `db:"updated_date"`
}
