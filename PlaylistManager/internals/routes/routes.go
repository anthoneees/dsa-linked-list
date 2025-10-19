// Package routes send the https routes to correct handlers
package routes

import (
	"net/http"
	"playlistmanager/internals/handlers"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/playlists", handlers.PlaylistHandler)
	mux.HandleFunc("/playlists/songs", handlers.SongHandler)

	return mux
}
