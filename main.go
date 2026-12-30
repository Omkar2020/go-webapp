package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8082"
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Go WebApp running via Jenkins CI/CD")
	fmt.Fprintf(w,"   ")
	fmt.Fprintf(w,"This is by Team -- clcd ")
	fmt.Fprintf(w,"Hi this is clcd Team")
	fmt.Fprintf(w,"Some more Test Changes")
    })

    log.Printf("Server starting on :%s", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}
