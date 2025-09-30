package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func (tm *TaskManager) Load() error {
	data, err := os.ReadFile(tm.filePath)
	if err != nil {
		// если файла нет, то создаем пустой список задач
		if os.IsNotExist(err) {
			tm.tasks = []Task{}
			tm.nextID = 1
			return nil
		}
		return err
	}

	if len(data) == 0 {
		tm.tasks = []Task{}
		tm.nextID = 1
		return nil
	}

	err = json.Unmarshal(data, &tm.tasks)
	if err != nil {
		return err
	}

	// вычисляем nextID
	maxID := 0
	for _, task := range tm.tasks {
		if task.Id > maxID {
			maxID = task.Id
		}
	}
	tm.nextID = maxID + 1
	return nil
}
func (tm *TaskManager) Save() error {
	file, err := os.OpenFile(tm.filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	b, err := json.MarshalIndent(tm.tasks, "", "  ")
	if err != nil {
		return err
	}
	_, err = file.Write(b)
	return err
}
func (tm *TaskManager) Add(description string) error {
	tm.tasks = append(tm.tasks, Task{Id: tm.nextID, Description: description, Status: "todo", CreatedAt: time.Now(), UpdatedAt: time.Now()})
	fmt.Printf("Task added successfully (ID: %d)\n", tm.nextID)
	tm.nextID++
	return tm.Save()
}
func (tm *TaskManager) Update(id int, description string) error {
	index := tm.findTaskIndexByID(id)
	if index == -1 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	tm.tasks[index].Description = description
	tm.tasks[index].UpdatedAt = time.Now()
	fmt.Printf("Task updated successfully (ID: %d)\n", id)
	return tm.Save()
}
func (tm *TaskManager) Delete(id int) error {
	index := tm.findTaskIndexByID(id)
	if index == -1 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	tm.tasks = append(tm.tasks[:index], tm.tasks[index+1:]...)
	fmt.Printf("Task deleted successfully (ID: %d)\n", id)
	return tm.Save()
}
func (tm *TaskManager) ShowList(s string) {
	if len(tm.tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}
	fmt.Println("ID\tDescription\tStatus\tCreatedAt\tUpdatedAt")
	for _, task := range tm.tasks {
		if task.Status == s || s == "" {
			fmt.Printf("%d\t%s\t%s\t%s\t%s\n", task.Id, task.Description, task.Status, task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339))
		}
	}
}

func (tm *TaskManager) Mark(id int, s string) error {
	index := tm.findTaskIndexByID(id)
	if index == -1 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	tm.tasks[index].Status = s
	tm.tasks[index].UpdatedAt = time.Now()
	fmt.Printf("Task marked as %s (ID: %d)\n", s, id)
	return tm.Save()
}

func (tm *TaskManager) Caller(function []string) error {
	if len(function) == 0 {
		return fmt.Errorf("no command provided")
	}
	switch function[0] {
	case "add":
		if len(function) < 2 {
			return fmt.Errorf("add command requires description")
		}
		description := strings.Join(function[1:], " ")
		return tm.Add(description)
	case "update":
		if len(function) < 3 {
			return fmt.Errorf("update command requires ID and description")
		}
		id, err := strconv.Atoi(function[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %s", function[1])
		}
		description := strings.Join(function[2:], " ")
		return tm.Update(id, description)
	case "delete":
		if len(function) < 2 {
			return fmt.Errorf("delete command requires ID")
		}
		id, err := strconv.Atoi(function[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %s", function[1])
		}
		return tm.Delete(id)
	case "mark-in-progress":
		if len(function) < 2 {
			return fmt.Errorf("mark-in-progress command requires ID")
		}
		id, err := strconv.Atoi(function[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %s", function[1])
		}
		return tm.Mark(id, "in-progress")
	case "mark-done":
		if len(function) < 2 {
			return fmt.Errorf("mark-done command requires ID")
		}
		id, err := strconv.Atoi(function[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %s", function[1])
		}
		return tm.Mark(id, "done")
	case "list":
		if len(function) < 2 {
			tm.ShowList("")
		} else {
			status := function[1]
			if status != "todo" && status != "in-progress" && status != "done" {
				return fmt.Errorf("invalid list command - %s", status)
			}
			tm.ShowList(status)
		}
		return nil
	default:
		return fmt.Errorf("command not recognized: %s", function[0])
	}
}

func (tm *TaskManager) findTaskIndexByID(id int) int {
	for i, task := range tm.tasks {
		if task.Id == id {
			return i
		}
	}
	return -1
}
