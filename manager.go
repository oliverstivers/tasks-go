package main

import (
	// "fmt"
	// "io"
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

var USED_TAGS map[int]bool

func create_from_file(filename string) []Task {
	var tasks []Task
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
	reader := bufio.NewScanner(f)
	for reader.Scan() {
		parse_line(reader.Text())
	}
	return tasks
}

func parse_line(task string) Task {
	words := strings.Fields(task)
	obj := Task{}

	for i, word := range words {
		// check if the first word marks as complete
		fmt.Println(word)

	}
	return Task{}
}

func get_unused_tagID() {

	num := rand.IntN(500)
	for USED_TAGS[num] {
		num = rand.IntN(500)
	}
	USED_TAGS[num] = true

}
