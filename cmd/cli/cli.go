package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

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

	path := flag.String("path", "./videos/", "Path for video file")
	fileFormat := flag.String("format", ".mp4", "Format for file")
	from := flag.String("from", "", "Start time")
	to := flag.String("to", "", "End time")
	fileName := flag.String("name", "", "Name for file")

	flag.CommandLine.Parse(c.Args[1:])

	videoURL := c.Args[0]

	client := &youtube.Client{}

	video, err := client.GetVideo(videoURL)
	if err != nil {
		return err
	}

	if *fileName == "" {
		*fileName = video.Title
	}

	format := video.Formats.WithAudioChannels()[0]

	stream, _, err := client.GetStream(video, &format)
	if err != nil {
		return err
	}
	defer stream.Close()

	// Ensure directory exists
	if err := os.MkdirAll(*path, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	fullPath := filepath.Join(*path, *fileName+*fileFormat)

	file, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Printf("Downloading %s...\n", video.Title)

	if _, err := io.Copy(file, stream); err != nil {
		return err
	}

	fmt.Println("Download complete!")

	if err := c.checkForCuttingArgs(*from, *to); err != nil {
		return err
	}

	if *from != "" || *to != "" {
		fmt.Println("Now cutting the video!")
		if err := c.cutVideo(fullPath, *from, *to, *fileFormat); err != nil {
			return err
		}
	}

	return nil
}

func (c *CLI) checkForCuttingArgs(from string, to string) error {
	if from == "" && to == "" {
		return nil
	}

	if from != "" {
		if _, err := parseTimeToSeconds(from); err != nil {
			return fmt.Errorf("invalid --from format: %w", err)
		}
	}

	if to != "" {
		if _, err := parseTimeToSeconds(to); err != nil {
			return fmt.Errorf("invalid --to format: %w", err)
		}
	}

	if from != "" && to != "" {
		fromSec, _ := parseTimeToSeconds(from)
		toSec, _ := parseTimeToSeconds(to)

		if fromSec >= toSec {
			return fmt.Errorf("--from must be less than --to")
		}
	}

	return nil
}
func parseTimeToSeconds(input string) (int, error) {
	parts := strings.Split(input, ":")

	switch len(parts) {

	case 3:
		h, err1 := strconv.Atoi(parts[0])
		m, err2 := strconv.Atoi(parts[1])
		s, err3 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil || err3 != nil {
			return 0, fmt.Errorf("invalid time format")
		}
		return h*3600 + m*60 + s, nil

	case 2:
		m, err1 := strconv.Atoi(parts[0])
		s, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return 0, fmt.Errorf("invalid time format")
		}
		return m*60 + s, nil

	case 1:
		s, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, fmt.Errorf("invalid time format")
		}
		return s, nil

	default:
		return 0, fmt.Errorf("invalid time format")
	}
}

func (c *CLI) cutVideo(input string, from string, to string, format string) error {
	output := strings.TrimSuffix(input, format) + "_cut" + format
	args := []string{}

	if from != "" {
		args = append(args, "-ss", from)
	}
	if to != "" {
		args = append(args, "-to", to)
	}

	args = append(args, "-i", input, "-c", "copy", output)
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error cutting video: %w", err)
	}
	fmt.Println("Video cut successfully!")
	return nil
}

func (c *CLI) printHelp() {
	fmt.Println("YouTube Video Downloader")
	fmt.Println("\nUsage:")
	fmt.Println("  youtube-video-downloader <video-url> [options]")
	fmt.Println("\nOptions:")
	fmt.Println("  --path string     Path where the video file will be saved (default: ./videos/)")
	fmt.Println("  --format string   File format extension (default: .mp4)")
	fmt.Println("  --name string     Custom name for the downloaded file (default: video title)")
	fmt.Println("  --from string     Start time for cutting video (format: HH:MM:SS, MM:SS, or SS)")
	fmt.Println("  --to string       End time for cutting video (format: HH:MM:SS, MM:SS, or SS)")
	fmt.Println("\nExamples:")
	fmt.Println("  youtube-video-downloader https://www.youtube.com/watch?v=dQw4w9WgXcQ")
	fmt.Println("  youtube-video-downloader https://www.youtube.com/watch?v=dQw4w9WgXcQ --path ./downloads/ --name myvideo")
	fmt.Println("  youtube-video-downloader https://www.youtube.com/watch?v=dQw4w9WgXcQ --from 0:30 --to 2:45")
}
