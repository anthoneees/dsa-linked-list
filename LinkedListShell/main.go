package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Replace with your server address if needed
const baseURL = "http://localhost:8080"

func main() {
	fmt.Println("Playlist Manager CLI")
	fmt.Println("Commands: add-playlist, delete-playlist, add-song, delete-song, list-playlists, list-songs, quit")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "quit" {
			fmt.Println("Exiting CLI")
			break
		}

		args := strings.Split(input, " ")
		switch args[0] {
		case "add-playlist":
			if len(args) < 3 {
				fmt.Println("Usage: add-playlist <id> <name>")
				continue
			}
			addPlaylist(args[1], strings.Join(args[2:], " "))
		case "delete-playlist":
			if len(args) < 2 {
				fmt.Println("Usage: delete-playlist <id>")
				continue
			}
			deletePlaylist(args[1])
		case "add-song":
			if len(args) < 5 {
				fmt.Println("Usage: add-song <playlistId> <songId> <title> <artist>")
				continue
			}
			addSong(args[1], args[2], args[3], strings.Join(args[4:], " "))
		case "delete-song":
			if len(args) < 3 {
				fmt.Println("Usage: delete-song <playlistId> <songId>")
				continue
			}
			deleteSong(args[1], args[2])
		case "list-playlists":
			listPlaylists()
		case "list-songs":
			if len(args) < 2 {
				fmt.Println("Usage: list-songs <playlistId>")
				continue
			}
			listSongs(args[1])
		default:
			fmt.Println("Unknown command:", args[0])
		}
	}
}

// ------------------- Playlist Operations -------------------

func addPlaylist(id, name string) {
	body := map[string]string{"id": id, "name": name}
	sendPost("/playlists", body)
}

func deletePlaylist(id string) {
	sendDelete(fmt.Sprintf("/playlists?id=%s", id))
}

func listPlaylists() {
	resp, err := http.Get(baseURL + "/playlists")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	var playlists []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&playlists)
	fmt.Println("Playlists:")
	for _, p := range playlists {
		fmt.Printf("- %s: %s\n", p["id"], p["name"])
	}
}

// ------------------- Song Operations -------------------

func addSong(playlistId, songId, title, artist string) {
	body := map[string]string{
		"playlistId": playlistId,
		"id":         songId,
		"title":      title,
		"artist":     artist,
	}
	sendPost("/playlists/songs", body)
}

func deleteSong(playlistId, songId string) {
	sendDelete(fmt.Sprintf("/playlists/songs?id=%s&playlistId=%s", songId, playlistId))
}

func listSongs(playlistId string) {
	resp, err := http.Get(fmt.Sprintf("%s/playlists/songs?playlistId=%s", baseURL, playlistId))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	var songs []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&songs)
	fmt.Println("Songs:")
	for _, s := range songs {
		fmt.Printf("- %s: %s by %s\n", s["id"], s["title"], s["artist"])
	}
}

// ------------------- HTTP Helpers -------------------

func sendPost(path string, body interface{}) {
	jsonData, _ := json.Marshal(body)
	resp, err := http.Post(baseURL+path, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Response Status:", resp.Status)
}

func sendDelete(path string) {
	req, err := http.NewRequest(http.MethodDelete, baseURL+path, nil)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Response Status:", resp.Status)
}
