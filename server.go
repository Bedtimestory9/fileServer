package main

import "net/http"

func main() {
	http.HandleFunc("/files", func(w http.ResponseWriter, h *http.Request) {
		http.ServeFile(w, h, "./filesToServe/")
	})

	http.ListenAndServe(":5000", nil)
}
