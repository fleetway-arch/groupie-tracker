package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var googleMapsAPIKey string

func init() {
	googleMapsAPIKey = os.Getenv("GOOGLE_MAPS_API_KEY")
	if googleMapsAPIKey == "" {
		googleMapsAPIKey = "AIzaSyC9am0MZP78DgCbe5GF7y_0tTla7cSfXHE"
		log.Println("Warning: Using default API key. Set GOOGLE_MAPS_API_KEY env variable.")
	}
}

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

type ArtistDetailData struct {
	Artist           Artist
	Locations        []string
	Dates            []string
	Relations        map[string][]string
	GoogleMapsAPIKey string
}

type IndexArtist struct {
	Artist
	Locations []string
}

// Function to clean location names
func cleanLocationName(location string) string {
	cleaned := strings.ReplaceAll(location, "_", " ")
	words := strings.Fields(cleaned)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
		}
	}
	return strings.Join(words, " ")
}

// Convert Go data to JSON for JavaScript
func toJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// Template functions
var funcMap = template.FuncMap{
	"toJSON": toJSON,
}

var tpl = template.Must(template.ParseFiles("index.html"))

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" || r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		http.Error(w, "Failed to fetch artists", 500)
		return
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		http.Error(w, "Failed to decode artists", 500)
		return
	}

	var indexArtists []IndexArtist
	for _, artist := range artists {
		id := strconv.Itoa(artist.ID)
		var locations []string
		resp, err := http.Get("https://groupietrackers.herokuapp.com/api/locations/" + id)
		if err == nil {
			var locResp LocationsResponse
			if json.NewDecoder(resp.Body).Decode(&locResp) == nil {
				locations = locResp.Locations
			}
			resp.Body.Close()
		}
		var cleanedLocations []string
		for _, loc := range locations {
			cleanedLocations = append(cleanedLocations, cleanLocationName(loc))
		}
		indexArtists = append(indexArtists, IndexArtist{
			Artist:    artist,
			Locations: cleanedLocations,
		})
	}

	tpl.Execute(w, indexArtists)
}

func ArtistDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" || r.URL.Path != "/artist" {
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
		http.Error(w, "Failed to fetch artist", 500)
		return
	}
	defer resp.Body.Close()

	var artist Artist
	if err := json.NewDecoder(resp.Body).Decode(&artist); err != nil {
		http.Error(w, "Failed to decode artist", 500)
		return
	}

	// Fetch locations
	var locations []string
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/locations/" + id)
	if err == nil {
		defer resp.Body.Close()
		var locResp LocationsResponse
		if json.NewDecoder(resp.Body).Decode(&locResp) == nil {
			locations = locResp.Locations
		}
	}

	// Fetch dates
	var dates []string
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/dates/" + id)
	if err == nil {
		defer resp.Body.Close()
		var datesResp DatesResponse
		if json.NewDecoder(resp.Body).Decode(&datesResp) == nil {
			dates = datesResp.Dates
		}
	}

	// Fetch relations
	var relations map[string][]string
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/relation/" + id)
	if err == nil {
		defer resp.Body.Close()
		var relationsResp RelationsResponse
		if json.NewDecoder(resp.Body).Decode(&relationsResp) == nil {
			relations = relationsResp.DatesLocations
		}
	}

	// Clean location names
	var cleanedLocations []string
	for _, loc := range locations {
		cleanedLocations = append(cleanedLocations, cleanLocationName(loc))
	}

	data := ArtistDetailData{
		Artist:           artist,
		Locations:        cleanedLocations,
		Dates:            dates,
		Relations:        relations,
		GoogleMapsAPIKey: googleMapsAPIKey,
	}

	tmpl, err := template.New("groupie.html").Funcs(funcMap).ParseFiles("groupie.html")
	if err != nil {
		http.Error(w, "Failed to parse template", 500)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to execute template", 500)
		return
	}
}

func main() {
	// Serve static files
	http.Handle("/style.css", http.FileServer(http.Dir(".")))
	http.Handle("/script.js", http.FileServer(http.Dir(".")))
	http.Handle("/groupie.html", http.FileServer(http.Dir(".")))
	http.Handle("/index.html", http.FileServer(http.Dir(".")))

	// Routes
	http.HandleFunc("/", ArtistHandler)
	http.HandleFunc("/artist", ArtistDetailHandler)

	port := ":8080"
	log.Printf("Server starting on http://localhost%s\n", port)
	http.ListenAndServe(port, nil)
}
