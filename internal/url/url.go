// Package url is
package url

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type URL struct {
	Scheme string
	Host   string
	Path   string
}

func New(url string) *URL {
	parts := strings.Split(url, "://")
	if len(parts) != 2 {
		panic(fmt.Sprintf("Expected a url with a :// but got %s", url))
	}
	rest := parts[1]
	if !strings.Contains(rest, "/") {
		rest = rest + "/"
	}
	host, path, _ := strings.Cut(rest, "/")
	instance := &URL{Scheme: parts[0], Host: host, Path: "/" + path}
	return instance
}

func (u *URL) Request() {
	url := fmt.Sprintf("%s:%d", u.Host, 80)
	conn, err := net.Dial("tcp", url)
	if err != nil {
		fmt.Printf("Error connecting to %s: %s", url, err)
		return
	}
	defer conn.Close()

	request := fmt.Sprintf("GET %s HTTP/1.0\r\nHost: %s\r\n\r\n", u.Path, u.Host)
	fmt.Fprint(conn, request)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
}
