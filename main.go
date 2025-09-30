package main

import (
	"fmt"
	"os"
)

func main() {
	tm := TaskManager{
		filePath: "tasks.json",
	}
	if len(os.Args) < 2 {
		return
	}

	err := tm.Load()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	err = tm.Caller(os.Args[1:])
	if err != nil {
		fmt.Println("Error:", err)
	}
}
