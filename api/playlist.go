package api

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

type SongInfos struct {
	Name   string
	Artist string
}

func GetPlaylistSongs() []SongInfos {
	var input string
	fmt.Print("Please enter a playlist file: ")
	fmt.Scan(&input)
	file, err := os.Open(input)
	if err != nil {
		log.Fatal("Invalid playlist file given: ", err.Error())
	}
	var playlist *csv.Reader = csv.NewReader(file)
	if playlist == nil {
		log.Fatal("Invalid playlist file format.")
	}
	var songs []SongInfos
	var index int = 0
	for {
		rec, err := playlist.Read()
		if index == 0 {
			index++
			continue
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		var song SongInfos = SongInfos{
			Name: strings.ReplaceAll(strings.ReplaceAll(strings.Trim(rec[1], ",-_/#~"), ",", ""), "-", ""),
			Artist: strings.ReplaceAll(strings.ReplaceAll(strings.Trim(rec[3], ",-_/#~"), ",", ""), "-", ""),
		}
		songs = append(songs, song)
		index++
	}
	fmt.Println("All songs names and artists have been retrieved.")
	return songs
}