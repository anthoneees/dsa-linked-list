// Package handlers playlists.go handles the /Playlists endpoint
package handlers

import (
	"encoding/json"
	"net/http"
	"playlistmanager/internals/models"
)

func PlaylistHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetPlaylists(w, r)
	case http.MethodPost:
		handleAddPlaylist(w, r)
	case http.MethodDelete:
		handleDeletePlaylist(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleGetPlaylists(w http.ResponseWriter, r *http.Request) {
	playlists := models.GetAll()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(playlists)
}

func handleAddPlaylist(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	var body requestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	models.AddPlaylist(body.ID, body.Name)
	if err := models.SavePlaylists(); err != nil {
		http.Error(w, "Failed to save playlists", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Playlists added successfully"))
}

func handleDeletePlaylist(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	if err := models.RemovePlaylist(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if err := models.SavePlaylists(); err != nil {
		http.Error(w, "Failed to save playlists changes", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Playlist deleted"))
}
