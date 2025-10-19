// Package handlers song.go handles playlists/songs endpoints
package handlers

import (
	"encoding/json"
	"net/http"
	"playlistmanager/internals/models"
)

func SongHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetSongs(w, r)
	case http.MethodPost:
		handleAddSong(w, r)
	case http.MethodDelete:
		handleDeleteSong(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleGetSongs(w http.ResponseWriter, r *http.Request) {
	playlistID := r.URL.Query().Get("playlistId")
	if playlistID == "" {
		http.Error(w, "Missing playlistId", http.StatusBadRequest)
		return
	}

	for _, p := range models.Playlists {
		if p.ID == playlistID {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p.Songs.Display())
			return
		}
	}
	http.Error(w, "Playlist not found", http.StatusNotFound)
}

func handleAddSong(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		PlaylistID string `json:"playlistId"`
		ID         string `json:"id"`
		Title      string `json:"title"`
		Artist     string `json:"artist"`
	}

	var body requestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	for _, p := range models.Playlists {
		if p.ID == body.PlaylistID {
			if p.Songs == nil {
				p.Songs = &models.SongList{}
			}

			if err := p.Songs.AddSong(body.ID, body.Title, body.Artist); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			if err := models.SavePlaylists(); err != nil {
				http.Error(w, "Failed to save playlists", http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)
			w.Write([]byte("Song added successfully"))
			return
		}
	}

	http.Error(w, "Playlist not found", http.StatusNotFound)
}

func handleDeleteSong(w http.ResponseWriter, r *http.Request) {
	playlistID := r.URL.Query().Get("playlistId")
	songID := r.URL.Query().Get("id")

	if playlistID == "" || songID == "" {
		http.Error(w, "Missing playlistId or id", http.StatusBadRequest)
		return
	}

	for _, p := range models.Playlists {
		if p.ID == playlistID {
			if err := p.Songs.RemoveBySongID(songID); err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}

			if err := models.SavePlaylists(); err != nil {
				http.Error(w, "Failed to save playlists", http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Song removed"))
			return
		}
	}

	http.Error(w, "Playlist not found", http.StatusNotFound)
}

// func SearchSong()
//
// func GetCurrentSong()
//
// func GetNextSong()
//
// func GetPrevSong()
//
// func MoveSongUp()
//
// func MoveSongDown()
