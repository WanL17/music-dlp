package main

import (
	"fmt"
	"log"
	"music-dlp/api"
	"music-dlp/config"
)

func main() {
	var cfg config.EnvConfig
	var err error = config.GetEnvVariables(&cfg)
	if err != nil  {
		log.Fatal(err)
	}
	var playlist []api.SongInfos = api.GetPlaylistSongs()
	api.DownloadSong(&cfg, playlist[0])
	fmt.Println("Song ", playlist[0].Name, " has been successfully downloaded.")
}