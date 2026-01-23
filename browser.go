package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/roberthoglund/browser.engineering-go/internal/url"
)

func show(body string) {
	inTag := false
	for _, ch := range body {
		if ch == '<' {
			inTag = true
		} else if ch == '>' {
			inTag = false
		} else if !inTag {
			fmt.Printf("%c", ch)
		}
	}
	fmt.Print("\n")
}

func main() {
	programLevel := new(slog.LevelVar)
	envLevel := strings.ToUpper(os.Getenv("LOG_LEVEL"))
	switch envLevel {
	case "DEBUG":
		programLevel.Set(slog.LevelDebug)
	case "WARN":
		programLevel.Set(slog.LevelWarn)
	case "ERROR":
		programLevel.Set(slog.LevelError)
	default:
		programLevel.Set(slog.LevelInfo)
	}

	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: programLevel})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	if len(os.Args) < 2 {
		slog.Error("Missing url to load.")
		os.Exit(1)
	}

	u := url.New(os.Args[1])
	body := u.Request()
	show(body)
}
