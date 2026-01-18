package web

import (
	"fmt"
	"html/template"
	"labm/data"
	"net/http"
)

var ts = template.Must(template.ParseGlob("./pages/*.html"))

func Start() {
	data.Load()
	routes()
	fs := http.FileServer(http.Dir("./files"))
	http.Handle("/files/", http.StripPrefix("/files/", fs))
	fmt.Println("Serwer startuje na http://localhost:8080/")
	http.ListenAndServe("localhost:8080", nil)
}
