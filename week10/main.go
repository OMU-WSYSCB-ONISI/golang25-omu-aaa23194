package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"time"
)

const saveFile = "public/memo.txt"

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/memo", http.StatusFound)
	})

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v\n", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	if _, err := fmt.Fprintf(w, "こんにちは from Codespace !"); err != nil {
		fmt.Println("write error:", err)
	}
}

func memo(w http.ResponseWriter, r *http.Request) {
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("ここにメモを記入してください。")
	}

	htmlText := html.EscapeString(string(text))
	s := "<html>" +
		"<h2>メモ帳</h2>" +
		"<style>textarea { width:99%; height:200px; }</style>" +
		"<form method='post' action='/mwrite'>" +
		"<textarea name='text'>" + htmlText + "</textarea><br>" +
		"<input type='submit' value='保存' />" +
		"</form></html>"

	if _, err := w.Write([]byte(s)); err != nil {
		fmt.Println("write error:", err)
	}
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if len(r.Form["text"]) == 0 {
		if _, err := w.Write([]byte("フォームから投稿してください。")); err != nil {
			fmt.Println("write error:", err)
		}
		return
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	text := "最終更新日時: " + now + "\n\n" + r.Form["text"][0]

	if err := os.WriteFile(saveFile, []byte(text), 0644); err != nil {
		fmt.Println("file write error:", err)
		return
	}

	fmt.Println("save memo at:", now)
	http.Redirect(w, r, "/memo", http.StatusFound)
}
