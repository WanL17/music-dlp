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
	fmt.Println("Songs download is starting...")
	for i := 0; i < len(playlist); i++ {
		api.DownloadSong(&cfg, playlist[i])
		fmt.Println(playlist[i].Name, " by ", playlist[i].Artist, " has been successfully downloaded.")
	}
	fmt.Println("All songs has been successfully downloaded.")
}