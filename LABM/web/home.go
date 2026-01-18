package web

import (
	"labm/data"
	"net/http"
)

// funkcja dla /
func homeFunc(w http.ResponseWriter, r *http.Request) {
	// odrzucenie innych żądań (tylko dla home)
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// przygotowanie danych
	movies := data.MoviesRandom(16)

	// sformatowanie danych pod szablon
	data := map[string]any{
		"Title":  "Strona główna",
		"Movies": movies,
	}

	// wykonanie szablonu
	ts.ExecuteTemplate(w, "home", data)
}
