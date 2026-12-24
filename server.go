package main

import "net/http"

func main() {
	http.HandleFunc("/dune1", func(w http.ResponseWriter, h *http.Request) {
		http.ServeFile(w, h, "./filesToServe/Dune.2021.2160p.HMAX.WEB-DL.DDP5.1.Atmos.HDR.HEVC-CM.mkv")
	})

	http.ListenAndServe(":5000", nil)
}
