package main

import (
	"fmt"

	todo "github.com/1set/todotxt"
)

type Status string

const (
	TODO  Status = "todo"
	DOING Status = "doing"
	DONE  Status = "done"
)

type TaskWrapper struct {
	Task todo.Task
	Status  Status
	TagID   int
}

func task_string(task TaskWrapper) {
	fmt.Printf("|    %s    |", task.Task.Priority)		
}
