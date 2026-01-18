package data

import (
	"bufio"
	"fmt"
	_ "image/jpeg"
	"os"
	"strconv"
	"strings"
	"time"
)

func Load() {
	// data from: https://huggingface.co/datasets/Pablinho/movies-dataset/
	file, err := os.Open("data/9000plus.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		data := strings.Split(scanner.Text(), ";")
		if len(data) != 9 {
			fmt.Println(data)
			continue
		}
		// fmt.Println(len(data))
		release, er1 := time.Parse("02/01/2006", data[0])
		popularity, er2 := strconv.ParseFloat(data[3], 64)
		votes, er3 := strconv.ParseFloat(data[4], 64)
		average, er4 := strconv.ParseFloat(data[5], 64)
		if er1 != nil || er2 != nil || er3 != nil || er4 != nil {
			fmt.Println(er1, er2, er3, er4)
			continue
		}
		gns := strings.Split(strings.ReplaceAll(data[7], " ", ""), ",")
		gnsobj := placeGenres(gns)
		urlname := strings.Split(data[8], "/")
		Movies = append(Movies, Movie{
			Id:         len(Movies),
			Release:    release,
			Title:      data[1],
			Overview:   data[2],
			Popularity: popularity,
			Votes:      votes,
			Average:    average,
			Language:   data[6],
			Genres:     gnsobj,
			Poster:     urlname[len(urlname)-1],
		})
		for _, genre := range gnsobj {
			genre.Movies = append(genre.Movies, &Movies[len(Movies)-1])
		}
	}
}

func placeGenres(names []string) []*Genre {
	list := []*Genre{}
	for _, name := range names {
		genre, ok := GenMap[name]
		if ok {
			list = append(list, genre)
		} else {
			genre := &Genre{
				Id:     len(Genres),
				Name:   name,
				Movies: []*Movie{},
			}
			list = append(list, genre)
			GenMap[name] = genre
			Genres = append(Genres, genre)
		}
	}
	return list
}
