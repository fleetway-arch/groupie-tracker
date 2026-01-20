package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type Artist struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}
type LocationsResponse struct {
	Locations []string `json:"locations"`
}

type DatesResponse struct {
	Dates []string `json:"dates"`
}

type RelationsResponse struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

var tpl = template.Must(template.ParseFiles("index.html"))

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		http.NotFound(w, r)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// 2. Get artists from API
	resp, _ := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	defer resp.Body.Close()

	tpl, _ = template.ParseFiles("index.html")
	var artists []Artist
	json.NewDecoder(resp.Body).Decode(&artists)
	// 3. Render HTML with artists data
	_ = tpl.Execute(w, artists)

}

// Add these structs near the top of main.go (after the Artist struct)

func ArtistDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		http.NotFound(w, r)
		return
	}

	if r.URL.Path != "/artist" {
		http.NotFound(w, r)
		return
	}
	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, "Missing artist ID", 400)
		return
	}

	idNum, err := strconv.Atoi(id)
	if err != nil || idNum > 53 {
		http.Error(w, "Invalid artist ID", 404)
		return
	}

	// Fetch artist
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists/" + id)
	if err != nil {
		http.Error(w, "Failed to fetch artist data", 500)
		return
	}
	defer resp.Body.Close()

	var artist Artist
	if err := json.NewDecoder(resp.Body).Decode(&artist); err != nil {
		http.Error(w, "Failed to decode artist data", 500)
		return
	}

	// Fetch locations
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/locations/" + id)
	var locations []string
	if err == nil {
		defer resp.Body.Close()
		var locResp LocationsResponse
		if json.NewDecoder(resp.Body).Decode(&locResp) == nil {
			locations = locResp.Locations
		}
	}

	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/dates/" + id)
	var dates []string
	if err == nil {
		defer resp.Body.Close()
		var datesResp DatesResponse
		if json.NewDecoder(resp.Body).Decode(&datesResp) == nil {
			dates = datesResp.Dates
		}
	}

	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/relation/" + id)
	var relations map[string][]string
	if err == nil {
		defer resp.Body.Close()
		var relationsResp RelationsResponse
		if json.NewDecoder(resp.Body).Decode(&relationsResp) == nil {
			relations = relationsResp.DatesLocations
		}
	}

	// Create a new struct that includes everything
	type ArtistWithExtras struct {
		Artist
		Locations []string
		Dates     []string
		Relations map[string][]string
	}

	data := ArtistWithExtras{
		Artist:    artist,
		Locations: locations,
		Dates:     dates,
		Relations: relations,
		// Add dates and relations if needed
	}

	tmpl, err := template.ParseFiles("groupie.html")
	if err != nil {
		http.Error(w, "Failed to parse template", 500)
		return
	}

	// Now template can use .Name, .Image, .Locations directly
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to execute template", 500)
		return
	}
}

// simple golang server not a lot to say
func main() {
	// Serve CSS from current directory (where main.go is)
	http.Handle("/style.css", http.FileServer(http.Dir(".")))
	http.Handle("/script.js", http.FileServer(http.Dir(".")))
	http.Handle("/groupie.html", http.FileServer(http.Dir(".")))
	http.Handle("/index.html", http.FileServer(http.Dir(".")))

	// Your route
	http.HandleFunc("/", ArtistHandler)
	http.HandleFunc("/artist", ArtistDetailHandler)

	port := ":8080"
	log.Printf("Server starting on http://localhost%s\n", port)
	http.ListenAndServe(port, nil)
}
