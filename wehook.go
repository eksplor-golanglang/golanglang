package main

import (
	"fmt"
	"io"
	"net/http"
)

func githubWebhook(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	fmt.Println(string(body))

	w.Write([]byte("OK"))
}

func main() {
	http.HandleFunc("/github", githubWebhook)

	fmt.Println("RUNNING 8080")

	http.ListenAndServe(":8080", nil)
}
