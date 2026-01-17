// Package url is
package url

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
)

type URL struct {
	Scheme          string
	Host            string
	Path            string
	ResponseHeaders map[string]string
}

func New(url string) *URL {
	parts := strings.Split(url, "://")
	if len(parts) != 2 {
		panic(fmt.Sprintf("expected a url with a :// but got %s", url))
	}
	rest := parts[1]
	if !strings.Contains(rest, "/") {
		rest = rest + "/"
	}
	host, path, _ := strings.Cut(rest, "/")
	instance := &URL{Scheme: parts[0], Host: host, Path: "/" + path, ResponseHeaders: make(map[string]string)}
	return instance
}

func (u *URL) Request() string {
	url := net.JoinHostPort(u.Host, "80")
	conn, err := net.Dial("tcp", url)
	if err != nil {
		log.Fatalf("error connecting to %s: %s", url, err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			fmt.Printf("failed to close connection: %v\n", err)
		}
	}()

	lines := []string{
		fmt.Sprintf("GET %s HTTP/1.0", u.Path),
		fmt.Sprintf("Host: %s", u.Host),
		"",
		"",
	}
	request := strings.Join(lines, "\r\n")
	// fmt.Printf("'%s'\n", request)
	_, err = fmt.Fprint(conn, request)
	if err != nil {
		log.Fatalf("error when sending request: %v\n", err)
	}

	reader := bufio.NewReader(conn)
	line, err := readLine(reader)
	if err != nil {
		log.Fatal(err)
	}

	statusline := strings.Split(line, " ")
	if len(statusline) < 3 {
		log.Fatalf("unexpected statusline: %s", statusline)
	}

	// version := statusline[0]
	// status := statusline[1]
	// explanation := statusline[2]
	// fmt.Printf("version=%s, status=%s, explanation=%s\n", version, status, explanation)

	// Read headers
	for {
		line, err = readLine(reader)
		if err != nil {
			log.Fatal(err)
		}

		if line == "" {
			break
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) < 2 {
			fmt.Fprintf(os.Stderr, "invalid header '%s'", line)
			continue
		}

		key := strings.ToLower(parts[0])
		value := strings.TrimSpace(parts[1])
		u.ResponseHeaders[key] = value
	}

	bodyBytes, err := io.ReadAll(reader)
	if err != nil {
		log.Fatal(err)
	}
	body := string(bodyBytes)
	return body
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func PrintHeaders(headers map[string]string) {
	for key, value := range headers {
		fmt.Printf("[%s] -> %q\n", key, value)
	}
}
