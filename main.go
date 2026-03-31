package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

type Task struct {
	Name string
	Cmd  string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-taskrunner <taskfile>")
		fmt.Println("\nTaskfile format (tasks.txt):")
		fmt.Println("  build: go build -o app")
		fmt.Println("  test: go test ./...")
		os.Exit(1)
	}

	tasks := parseTaskfile(os.Args[1])
	
	fmt.Printf("🚀 Running %d tasks...\n\n", len(tasks))
	
	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Add(1)
		go func(t Task) {
			defer wg.Done()
			runTask(t)
		}(task)
	}
	
	wg.Wait()
	fmt.Println("\n✅ All tasks completed")
}

func parseTaskfile(filename string) []Task {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var tasks []Task
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			tasks = append(tasks, Task{
				Name: strings.TrimSpace(parts[0]),
				Cmd:  strings.TrimSpace(parts[1]),
			})
		}
	}
	
	return tasks
}

func runTask(task Task) {
	fmt.Printf("📋 %s: %s\n", task.Name, task.Cmd)
	
	parts := strings.Fields(task.Cmd)
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		fmt.Printf("❌ %s failed: %v\n", task.Name, err)
	} else {
		fmt.Printf("✅ %s completed\n", task.Name)
	}
}
