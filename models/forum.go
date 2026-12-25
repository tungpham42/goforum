package models

import "time"

type Category struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	ThreadsCount int       `json:"threads_count" model:"count"`

	Threads []Thread `json:"threads,omitzero" model:"has_many"`
}

type Thread struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	CategoryID   int64     `json:"category_id"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	RepliesCount int       `json:"replies_count" model:"count"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Category *Category `json:"category,omitzero" model:"belongs_to"`
	Replies  []Reply   `json:"replies,omitzero" model:"has_many"`
}

type Reply struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ThreadID  int64     `json:"thread_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
