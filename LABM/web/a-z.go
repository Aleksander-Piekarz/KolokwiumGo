package web

import (
	"fmt"
	"labm/data"
	"net/http"
	"sort"
	"strings"
)

// funkcja dla /a-z/
func azFunc(w http.ResponseWriter, r *http.Request) {
	// przygotowanie danych
	letters := []string{}
	for letter := 'a'; letter <= 'z'; letter++ {
		letters = append(letters, string(letter))
	}

	// sformatowanie danych pod szablon
	data := map[string]any{
		"Title":   "Filmy alfabetycznie",
		"Letters": letters,
	}

	// wykonanie szablonu
	ts.ExecuteTemplate(w, "az", data)
}

// funkcja dla /a-z/{letter}
func azletterFunc(w http.ResponseWriter, r *http.Request) {
	// przygotowanie danych
	letter := r.PathValue("letter")
	movies := data.MoviesFilter(func(m *data.Movie) bool {
		return strings.ToLower(string(m.Title[0])) == letter
	})
	sort.Slice(movies, func(i, j int) bool {
		return movies[i].Title < movies[j].Title
	})

	// sformatowanie danych pod szablon
	data := map[string]any{
		"Title":  fmt.Sprintf("Filmy na literę %s", letter),
		"Movies": movies,
	}

	// wykonanie szablonu
	ts.ExecuteTemplate(w, "azletter", data)
}
