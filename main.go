package main

import (
	"fmt"
	"log"
	"net/http"
	"unit-converter/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/convert", handler.HandleConvert)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "views/index.html")
	})
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	

	server := http.Server{
		Addr:    "localhost:1234",
		Handler: mux,
	}

	fmt.Println("Server is running on port 1234")
	log.Fatal(server.ListenAndServe())

}
