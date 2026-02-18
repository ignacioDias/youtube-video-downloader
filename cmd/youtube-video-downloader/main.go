package main

import (
	"os"
	"youtube-video-downloader/cmd/cli"
)

func main() {
	cli := cli.CLI{
		Args: os.Args[1:],
	}
	if err := cli.Start(); err != nil {
		panic(err)
	}
}
