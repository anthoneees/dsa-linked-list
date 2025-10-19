# Playlist Manager & DSA LinkedList

This repository contains two distinct components:

1. **Playlist Manager** – A full-featured Go web server and CLI for managing playlists and songs using a custom doubly-linked circular list.
2. **DSA LinkedList (Python)** – A standalone Python implementation of a singly linked list for data structure practice and reference.

---

## Project Structure

```
.
├── LinkedListDSA/
│   └── linked_list.py              # Python implementation of singly linked list
├── LinkedListShell/                # CLI interface for interacting with the Go server
│   └── main.go
├── playlistmanager/
│   ├── data/
│   │   └── playlists.json          # Persistent playlist storage
│   └── internals/
│       ├── handlers/               # HTTP handlers for playlists and songs
│       ├── models/                 # Data models and linked list logic
│       └── routes/                 # Route registration
└── main.go                         # Entry point for Go server
```

---

## DSA LinkedList (Python)

A simple implementation of a singly linked list for educational use.

### Features

- `insertAtBeginning(val)`
- `insertAtEnd(val)`
- `insertAtIndex(index, val)`
- `deleteFromBeginning()`
- `deleteFromEnd()`
- `deleteNode(val)`
- `deleteAtIndex(index)`
- `size()`
- `display()`

### Example

```python
ll = LinkedList()
ll.insertAtBeginning(10)
ll.insertAtEnd(20)
ll.insertAtIndex(1, 15)
ll.display()
```

Output:
```
index  0  value:  10
index  1  value:  15
index  2  value:  20
```

> This Python file is **not used** in the Go Playlist Manager. It’s included for reference and learning.

---

## Playlist Manager (Go)

A RESTful API and CLI for managing playlists and songs, backed by a custom doubly-linked circular list.

### Features

#### Playlists
- `GET /playlists` – List all playlists
- `POST /playlists` – Add a new playlist
- `DELETE /playlists?id=<id>` – Delete a playlist

#### Songs
- `GET /playlists/songs?playlistId=<id>` – List songs in a playlist
- `POST /playlists/songs` – Add a song to a playlist
- `DELETE /playlists/songs?id=<songId>&playlistId=<id>` – Remove a song

### Data Structure

Songs are stored in a circular doubly-linked list (`SongList`) with efficient traversal and reordering capabilities.

### Persistence

Playlists and songs are saved to `data/playlists.json`. On server startup, data is loaded and reconstructed into memory.

---

## CLI Interface

Located in `/LinkedListShell`, this command-line tool interacts with the Go server.

### Commands

```bash
add-playlist <id> <name>
delete-playlist <id>
add-song <playlistId> <songId> <title> <artist>
delete-song <playlistId> <songId>
list-playlists
list-songs <playlistId>
quit
```

Example:
```bash
> add-playlist chill Chill Vibes
> add-song chill s1 "Ocean Eyes" "Billie Eilish"
> list-songs chill
```

---

## Setup & Run

### Go Server

```bash
cd playlistmanager
go run main.go
```

Server runs at: `http://localhost:8080`

### CLI

```bash
cd LinkedListShell
go run main.go
```

---

## Purpose

This repo demonstrates:
- Linked list fundamentals in Python
- Real-world usage of linked lists in Go
- RESTful API design
- CLI interaction with a backend server

---

Let me know if you'd like a logo, diagram, or contribution guidelines added!
