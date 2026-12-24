package main

import (
	"log"
	"net/http"
)

func main() {
	// INFO: to serve the file, the url seesm to have to end with the file extension
	http.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		asset := r.URL.Path[7:]
		http.ServeFile(w, r, "./filesToServe/"+asset)
	})

	log.Fatal(http.ListenAndServe(":5000", nil))
}
