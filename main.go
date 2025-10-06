package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Todo struct {
	Id          int
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func saveTodo(todos []Todo) {
	out, err := json.MarshalIndent(todos, "", " ")
	if err != nil {
		fmt.Println("Failed marshalling: ", err)
		return
	}
	writeErr := os.WriteFile("todos.json", out, 0644)
	if writeErr != nil {
		fmt.Println("Failed writing file: ", writeErr)
		return
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if ok := scanner.Scan(); !ok {
		fmt.Println("Input error")
		return
	}
	command := strings.Fields(scanner.Text())
	data, err := os.ReadFile("todos.json")
	if err != nil {
		if os.IsNotExist(err) {
			data = []byte("[]")
		} else {
			fmt.Println("Error reading file: ", err)
			return
		}
	}
	if len(data) == 0 {
		data = []byte("[]")
	}
	var todos []Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		fmt.Println("Error unmarshalling: ", err)
		return
	}
	if command[0] == "add" && len(command) > 1 {
		todos = append(todos, Todo{Id: rand.Intn(1000), Description: strings.Join(command[1:], " "), Status: "todo", CreatedAt: time.Now()})
		saveTodo(todos)
		return
	}
	if command[0] == "list" {
		for _, v := range todos {
			fmt.Println(v)
		}
	}
	if command[0] == "update" && len(command) >= 3 {
		id, err := strconv.Atoi(command[1])
		if err != nil {
			fmt.Println("Error. ID must be integer")
			return
		}
		for i, v := range todos {
			if v.Id == id {
				todos[i].Description = strings.Join(command[2:], " ")
				todos[i].UpdatedAt = time.Now()
				saveTodo(todos)
				return
			}
		}

	}
	if command[0] == "mark-in-progress" && len(command) == 2 {
		id, err := strconv.Atoi(command[1])
		if err != nil {
			fmt.Println("Error. ID must be integer")
			return
		}
		for i, v := range todos {
			if v.Id == id {
				todos[i].Status = "in-progress"
				todos[i].UpdatedAt = time.Now()
				saveTodo(todos)
				return
			}
		}
	}
	if command[0] == "mark-done" && len(command) == 2 {
		id, err := strconv.Atoi(command[1])
		if err != nil {
			fmt.Println("Error. ID must be integer")
			return
		}
		for i, v := range todos {
			if v.Id == id {
				todos[i].Status = "done"
				todos[i].UpdatedAt = time.Now()
				saveTodo(todos)
				return
			}
		}
	}
	if command[0] == "delete" && len(command) == 2 {
		id, err := strconv.Atoi(command[1])
		if err != nil {
			fmt.Println("Error. ID must be integer")
			return
		}
		for i, v := range todos {
			if v.Id == id {
				todos = slices.Delete(todos, i, i+1)
				saveTodo(todos)
				return
			}
		}

	}

}
