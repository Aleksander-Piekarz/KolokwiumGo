package data

var Genres = []*Genre{}
var GenMap = map[string]*Genre{}

type Genre struct {
	Id     int
	Name   string
	Movies []*Movie
}

func GenresCopy() []*Genre {
	genres := make([]*Genre, len(Genres))
	copy(genres, Genres)
	return genres
}
