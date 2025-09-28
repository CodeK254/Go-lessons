package main

import (
    "errors"
    "fmt"
)

// Example of expected error
func readFile(name string) (string, error) {
    if name == "" {
        return "", errors.New("filename cannot be empty")
    }
    if name == "corrupt" {
        panic("file system corruption!") // unexpected issue
    }
    return "File content here", nil
}

func safeRead(name string) {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from panic:", r)
        }
    }()

    content, err := readFile(name)
    if err != nil {
        fmt.Println("Handled error:", err)
        return
    }
    fmt.Println("File content:", content)
}

func main() {
    safeRead("")       // error
    safeRead("corrupt") // panic → recover
    safeRead("data.txt") // success
}
