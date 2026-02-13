package main

import "time"

type Todo struct {
	Title     string
	Completed bool
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type Todos []Todo
