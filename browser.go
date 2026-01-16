package main

import (
	"fmt"

	"github.com/roberthoglund/browser.engineering-go/internal/url"
)

func main() {
	url := url.New("http://example.org")
	fmt.Printf("%+v\n", url)
	url.Request()
}
