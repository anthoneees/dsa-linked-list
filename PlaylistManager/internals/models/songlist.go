// Package models implement the data strucutre for the platlist manager
// defines a Song via SongNode and a list of songs nodes SongList
// also contains a playlist which represents a list of songlists
package models

import (
	"errors"
)

type SongNode struct {
	ID     string    `json:"id"`
	Title  string    `json:"title"`
	Artist string    `json:"artist"`
	Next   *SongNode `json:"-"`
	Prev   *SongNode `json:"-"`
}

type SongList struct {
	Head *SongNode `json:"-"`
	Tail *SongNode `json:"-"`
	Size int       `json:"-"`
}

type Song struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
}

// AddSong - adds a song to the song list at the end(tail) of the list
// So we can add songs to the playlists
func (list *SongList) AddSong(id string, title string, artist string) error {
	// if list is empty slighly have to set head and tail of the list and prev/next will point to itself
	if list.Size == 0 {
		newNode := SongNode{ID: id, Title: title, Artist: artist, Next: nil, Prev: nil}
		newNode.Next = &newNode
		newNode.Prev = &newNode

		list.Head = &newNode
		list.Tail = &newNode

		list.Size++

		return nil
	}

	// Check if node is already in the playlist
	_, err := list.findSongByID(id)
	if err == nil {
		return errors.New("song already in playlist")
	}

	// Create new Node with Next = head and prev = tail
	newNode := SongNode{ID: id, Title: title, Artist: artist, Next: list.Head, Prev: list.Tail}

	// set Heads prev to this node since circular and set tails next to new Node
	list.Head.Prev = &newNode
	list.Tail.Next = &newNode

	// New node is the new tail
	list.Tail = &newNode

	// increment list
	list.Size++
	return nil
}

// RemoveBySongID - searches the list for the song id and removes it once found
// So we can remove songs from the playlist
func (list *SongList) RemoveBySongID(id string) error {
	targetSong, err := list.findSongByID(id)
	if err != nil {
		return errors.New("error: song ID not found")
	}

	prevSong := targetSong.Prev
	nextSong := targetSong.Next

	targetSong.Next = nil
	targetSong.Prev = nil

	if list.Size == 1 {
		list.Head = nil
		list.Tail = nil
		list.Size--
		return nil
	}

	prevSong.Next = nextSong
	nextSong.Prev = prevSong

	if targetSong == list.Tail {
		list.Tail = prevSong
	}
	if targetSong == list.Head {
		list.Head = nextSong
	}

	list.Size--
	return nil
}

// MoveUp - Move the given node up in order
// So we can change the order of the songs in the playlist
func (list *SongList) MoveUp(id string) error { return nil }

// MoveDown - Move the given node down in order
// so we can change the order of the songs in the playlist
func (list *SongList) MoveDown(id string) error { return nil }

// GetNext - return the node after the given node in the list
// so we can traverse the playlist
func (list *SongList) GetNext(id string) (*SongNode, error) { return nil, nil }

// GetPrev - return the node before the given node in the list
// so we can traverse the playlist
func (list *SongList) GetPrev(id string) (*SongNode, error) { return nil, nil }

// Display - return a list of all the nodes in the list
// so we can view all the songs in the playlist
func (list *SongList) Display() []SongNode {
	songArr := make([]SongNode, 0, list.Size)
	cur := list.Head

	if cur == nil {
		return songArr
	}

	for {
		songArr = append(songArr, *cur)
		cur = cur.Next
		if cur == list.Head {
			break
		}
	}
	return songArr
}

func (list *SongList) LinkedToSong() []Song {
	songArr := make([]Song, 0, list.Size)
	cur := list.Head
	if cur == nil {
		return songArr
	}

	for i := 0; i < list.Size; i++ {
		newSong := Song{ID: cur.ID, Title: cur.Title, Artist: cur.Artist}
		songArr = append(songArr, newSong)
		cur = cur.Next
	}
	return songArr
}

// findNodeById - given an id return the node with that id
// this is a helper function most of the functions above need to find the
// node by id and I dont want to rewrite this everytime
func (list *SongList) findSongByID(id string) (*SongNode, error) {
	cur := list.Head
	if cur == nil {
		return nil, errors.New("list is empty")
	}

	for {
		if cur.ID == id {
			return cur, nil
		}
		cur = cur.Next
		if cur == list.Head {
			break
		}
	}
	return nil, errors.New("item not found")
}
