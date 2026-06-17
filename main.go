package main

import "fmt"

func main(){
	fmt.Println("hello world")
	
	tasks := create_from_file("todo.txt")
	fmt.Println(tasks)
}
