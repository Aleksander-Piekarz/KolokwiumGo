package web

import "net/http"

func routes() {
	http.HandleFunc("/", homeFunc)
	http.HandleFunc("/a-z/", azFunc)
	http.HandleFunc("/a-z/{letter}", azletterFunc)
}
