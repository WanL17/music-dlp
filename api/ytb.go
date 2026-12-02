package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"music-dlp/config"
	"net/http"
	"strings"

	"github.com/lrstanley/go-ytdlp"
)

type YtbVideo struct {
	Items []struct {
		Id struct {
			VideoId string `json:"videoId"`
		} `json:"id"`
	} `json:"items"`
}

func BuildSearchRequest(song SongInfos, link string, apiKey string) string {
	var artist []string = strings.Split(song.Artist, " ")
	var name []string = strings.Split(song.Name, " ")
	var video []string = append(artist, name...)
	var req string = fmt.Sprint(link, video[0])
	for i := 1; i < len(video); i++ {
		req = fmt.Sprint(req, "+", video[i])
	}
	req = fmt.Sprint(req, "&key=", apiKey)
	return req
}

func getSongVideoId(cfg *config.EnvConfig, song SongInfos) string {
	var req string = BuildSearchRequest(song, "https://www.googleapis.com/youtube/v3/search?part=snippet&type=video&maxResults=1&q=", cfg.ApiKey)
	response, err :=MakeRequest(http.MethodGet, req, nil, nil)
	if err != nil {
		log.Fatal(err.Error())
	}
	if response.StatusCode != http.StatusOK {
		log.Fatal("error: received status code: ", response.Status)
	}
	decoder := json.NewDecoder(response.Body)
	var video YtbVideo
	err = decoder.Decode(&video)
	if err != nil {
		log.Fatal("error decoding response body: ", err.Error())
	}
	return video.Items[0].Id.VideoId
}

func DownloadSong(cfg *config.EnvConfig, song SongInfos) {
	var videoId string = getSongVideoId(cfg, song)
	dl := ytdlp.New().
		FormatSort("res,ext:mp4").
		RecodeVideo("mp3").
		Output("%(title)s.%(ext)s")
	_, err := dl.Run(context.TODO(), fmt.Sprint("https://www.youtube.com/watch?v=", videoId))
	if err != nil {
		panic(err)
	}
}