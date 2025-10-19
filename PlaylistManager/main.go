package main

import (
	"fmt"
	"log"
	"net/http"
	"playlistmanager/internals/models"
	"playlistmanager/internals/routes"
)

func main() {
	if err := models.LoadPlaylists(); err != nil {
		log.Println("Warning: could not load playlists:", err)
	}

	mux := routes.RegisterRoutes()
	fmt.Println("server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
