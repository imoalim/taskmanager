package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Task struct {
	Id       int
	TaskName string
	DueDate  time.Time
	TaskInfo string
	Status   string
}

func main() {
	// var task Task
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Willkomen zum TaskManger")

	for {

		fmt.Println("[1] Task erstellen")
		fmt.Println("[2] Tasks anzeigen")
		fmt.Println("[0] Beenden")

		choice, err := reader.ReadString('\n')

		input := strings.TrimSpace(choice)
		if err != nil {

			fmt.Println("\nEingabe konnte nicht gelesen werden.")

		}
		switch input {

		case "1":
			fmt.Println("Task wird erstellt")

		case "2":
			fmt.Println("Task wird angezeigt")

		case "0":
			fmt.Println("Bis bald")
			return

		default:
			fmt.Println("\nUngültige Eingabe\nEingabe:", choice)

		}

	}

}
