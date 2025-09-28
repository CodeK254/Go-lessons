package main

import "fmt"

func main(){
	scores := []map[string]string {
		{"student": "Titus Kariuki"}, 
		{"student": "Denis Mutai"}, 
		{"student": "Miriam Wanjohi"}, 
		{"student": "Timothy Maina"},
	}

	fmt.Println("Scores list is: ", scores)
}