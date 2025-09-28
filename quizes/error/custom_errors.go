// package main

// import "fmt"

// type MyError struct {
//     Code    int
//     Message string
// }

// func (e *MyError) Error() string {
//     return fmt.Sprintf("Error %d: %s", e.Code, e.Message)
// }

// func riskyOperation(success bool) error {
//     if !success {
//         return &MyError{404, "Data not found"}
//     }
//     return nil
// }

// func main() {
//     err := riskyOperation(false)
//     if err != nil {
//         fmt.Println("Failed:", err)
//     }
// }
