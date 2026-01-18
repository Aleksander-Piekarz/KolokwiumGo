package data

import (
	"math/rand"
	"time"
)

var Movies = []Movie{}

type Movie struct {
	Id         int
	Title      string
	Release    time.Time
	Overview   string
	Popularity float64
	Votes      float64
	Average    float64
	Language   string
	Genres     []*Genre
	Poster     string
}

func MoviesRandom(n int) []*Movie {
	all := make([]int, len(Movies))
	for i := range all {
		all[i] = i
	}
	movies := make([]*Movie, n)
	for i := range n {
		index := rand.Intn(len(Movies) - i)
		movies[i] = &Movies[all[index]]
		all[index] = all[len(all)-i-1]
	}
	return movies
}

func MoviesFilter(test func(*Movie) bool) []*Movie {
	movies := []*Movie{}
	for _, movie := range Movies {
		if test(&movie) {
			movies = append(movies, &movie)
		}
	}
	return movies
}

func MoviecCopy() []*Movie {
	movies := make([]*Movie, len(Movies))
	for i, movie := range Movies {
		movies[i] = &movie
	}
	return movies
}
