package main

import "fmt"

type NotFound struct{ ID int }

func (e *NotFound) Error() string { return fmt.Sprintf("id %d not found", e.ID) }

func find(id int) error {
	if id > 100 {
		return &NotFound{id}
	}
	return nil
}

func main() {
	err := find(500)
	if err != nil {
		fmt.Printf("Error is %T is type\n", err)
	} else {
		fmt.Println("no error found")
	}

}
