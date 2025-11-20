package main

import (
    "fmt"
    "net/http"
    "time"
)

func main() {
    http.HandleFunc("/info", infoHandler)

    fmt.Println("Server running on http://localhost:8080/info")
    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        fmt.Println("Server error:", err)
    }
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
    now := time.Now().Format("15:04")

    ua := r.Header.Get("User-Agent")

    fmt.Fprintf(w, "今の時刻は%sで，利用しているブラウザは「%s」ですね。\n", now, ua)
}
