package main

import (
	"fmt"
	"log"
	"os"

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
	if len(os.Args) < 2 {
		log.Fatal("Missing url to load.")
	}

	u := url.New(os.Args[1])
	body := u.Request()
	show(body)
}
