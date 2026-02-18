package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/kkdai/youtube/v2"
)

type CLI struct {
	Args []string
}

var ErrInvalidArg = errors.New("Invalid argument! Try with \"--help\"")

func (c *CLI) Start() error {
	if len(c.Args) == 0 {
		return ErrInvalidArg
	}
	if c.Args[0] == "--help" {
		c.printHelp()
		return nil
	}

	client := &youtube.Client{}
	path := flag.String("path", "./videos/", "Path for video file")
	fileFormat := flag.String("format", ".mp4", "Format for file")

	video, err := client.GetVideo(c.Args[0])
	if err != nil {
		log.Fatalf("Error getting video info: %v", err)
	}

	fileName := flag.String("name", video.Title, "Name for file")

	format := video.Formats.WithAudioChannels()[0] // Select a format with audio

	stream, _, err := client.GetStream(video, &format)
	if err != nil {
		return err
	}
	defer stream.Close()

	file, err := os.Create(*path + *fileName + *fileFormat)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Printf("Downloading %s to %s...\n", video.Title, file.Name())
	if _, err := io.Copy(file, stream); err != nil {
		return err
	}

	fmt.Println("Download complete!")

	return nil
}

func (c *CLI) printHelp() {
	fmt.Println("YouTube Video Downloader")
	fmt.Println("\nUsage:")
	fmt.Println("  youtube-video-downloader <video-url> [options]")
	fmt.Println("\nOptions:")
	fmt.Println("  --path string     Path where the video file will be saved (default: current directory)")
	fmt.Println("  --format string   File format extension (default: .mp4)")
	fmt.Println("  --name string     Custom name for the downloaded file (default: video title)")
	fmt.Println("\nExamples:")
	fmt.Println("  youtube-video-downloader https://www.youtube.com/watch?v=dQw4w9WgXcQ")
	fmt.Println("  youtube-video-downloader https://www.youtube.com/watch?v=dQw4w9WgXcQ --path ./downloads/ --name myvideo")
}
