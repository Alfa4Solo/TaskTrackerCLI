package main

import (
	"fmt"
)

func main() {
	tm := TaskManager{
		filePath: "tasks.json",
	}
	var err error
	fmt.Print("Hi! This is yor personal Task Tracker(^`w`^)\nWhat shall i do(lib task-cli)?\n")
	err = tm.Load()
	if err != nil {
		fmt.Println(err)
		return
	}
	for {
		cmdCommand := StartMenu()
		err = tm.Caller(cmdCommand)
		if err != nil {
			fmt.Println(err)
		}
	}
}
