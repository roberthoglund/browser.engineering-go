package main

import (
	"fmt"

	"github.com/roberthoglund/browser.engineering-go/internal/url"
)

func main() {
	u := url.New("http://example.org")
	body := u.Request()
	url.PrintHeaders(u.ResponseHeaders)
	fmt.Println(body)
}
