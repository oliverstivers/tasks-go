package main

import "time"

type Status string

const (
	TODO  Status = "todo"
	DOING Status = "doing"
	DONE  Status = "done"
)

type Task struct {
	Name     string
	Status   Status
	Due      time.Time
	Category string
	TagID    int
	Priority string 
}
