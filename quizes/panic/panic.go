package main

import "fmt"

func checkAge(age int) {
    if age < 0 {
        panic("Age cannot be negative!")
    }
    fmt.Println("Age is:", age)
}

func main() {
    checkAge(-5)
    fmt.Println("This will not run")
}
