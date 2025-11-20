package main

import (
    "fmt"
    "math/rand"
    "net/http"

)

func main() {

    http.HandleFunc("/webfortune", webfortuneHandler)

    fmt.Println("Server running on http://localhost:8080/webfortune")

    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        fmt.Println("Server error:", err)
    }
}

func webfortuneHandler(w http.ResponseWriter, r *http.Request) {
    var fortunes = []string{"大吉", "中吉", "吉", "凶"}

    var i int = rand.Intn(len(fortunes))

    fmt.Fprintf(w, "今の運勢は%sです\n", fortunes[i])
}
