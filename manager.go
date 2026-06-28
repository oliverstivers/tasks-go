package main

import (
	// "fmt"
	// "io"
	// "bufio"
	// "fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	// "strings"

	todo "github.com/1set/todotxt"
)

var USED_TAGS = make(map[int]bool)

func create_from_file(filename string) []TaskWrapper {
	wrapper_list := []TaskWrapper{}
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	path := filepath.Join(home, filename)
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	tasklist, err := todo.LoadFromFile(f)
	if err != nil {
		panic(err)
	}

	for _, task := range tasklist {
		wrapper := TaskWrapper{TagID: get_unused_tagID()}
		if task.Completed {
			wrapper.Status = DONE
		} else {
			wrapper.Status = TODO
		}
		wrapper_list = append(wrapper_list, wrapper)
		task_string(wrapper)
	}

	return wrapper_list
}

func get_unused_tagID() int {

	num := rand.IntN(500)
	for USED_TAGS[num] {
		num = rand.IntN(500)
	}
	USED_TAGS[num] = true
	return num

}
