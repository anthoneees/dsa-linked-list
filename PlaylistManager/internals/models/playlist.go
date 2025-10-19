package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Playlist struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	Songs *SongList `json:"-"`
}

type playlistData struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Songs []Song `json:"songs"`
}

var Playlists []*Playlist

// LoadPlaylists load data from db(json) so we can
// store playlists from the db in memory
// unmarshal into simple memory without pointers then rebuild linked lists
// by calling add functions
func LoadPlaylists() error {
	jsonFile, err := os.ReadFile("data/playlists.json")
	if err != nil {
		return err
	}
	fmt.Println("Opened playlists.json")

	var playlistsData []playlistData
	err = json.Unmarshal(jsonFile, &playlistsData)
	if err != nil {
		return err
	}

	// loop through each item that get marshalled into memory and setup the linked lists
	// and set it to local memory
	for _, data := range playlistsData {
		// add data to playlist slice with linked lists attatched
		AddPlaylist(data.ID, data.Name)
		playlist := Playlists[len(Playlists)-1] // get the newly added playlist
		playlist.Songs = &SongList{}

		for _, v := range data.Songs {
			err = playlist.Songs.AddSong(v.ID, v.Title, v.Artist)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// SavePlaylists save changes made to memory to the database(json)
// convert linked lists from memory into simple arrays and marshal into JSON
func SavePlaylists() error {
	var dataToSave []*playlistData

	for _, v := range Playlists {
		newList := &playlistData{ID: v.ID, Name: v.Name}
		newList.Songs = v.Songs.LinkedToSong()
		dataToSave = append(dataToSave, newList)
	}

	jsonData, err := json.MarshalIndent(dataToSave, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("data/playlists.json", jsonData, 0644)
}

// AddPlaylist - Add a playlist object
// so we can create new playlists
func AddPlaylist(id, name string) error {
	// Check if playlist with same ID already exists
	for _, p := range Playlists {
		if p.ID == id {
			return errors.New("Playlist ID already exists")
		}
	}

	// If unique, create and append
	newPlaylist := Playlist{
		ID:    id,
		Name:  name,
		Songs: &SongList{},
	}
	Playlists = append(Playlists, &newPlaylist)
	return nil
}

// RemovePlaylist - remove a playlist objec t
// so we can remove playlists
func RemovePlaylist(id string) error {
	if len(Playlists) == 0 {
		return nil
	}
	for i, v := range Playlists {
		if v.ID == id {
			Playlists = append(Playlists[:i], Playlists[i+1:]...)
			return nil
		}
	}
	return errors.New("playlist ID not found")
}

// SetName - change the name of a playlist
// so we can edit playlists after theyve been create
// func SetName()

// GetAll - return all playlists
// so we can view all playlists
func GetAll() []*Playlist {
	result := make([]*Playlist, len(Playlists))
	copy(result, Playlists)
	return result
}
