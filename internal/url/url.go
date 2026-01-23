// Package url is
package url

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strings"
)

type URL struct {
	Scheme          string
	Port            string
	Host            string
	Path            string
	ProxyHost       string
	ProxyPort       string
	ResponseHeaders map[string]string
}

func New(url string) *URL {
	parts := strings.Split(url, "://")
	if len(parts) != 2 {
		slog.Error("invalid url format", "url", url, "expected_separator", "://")
		os.Exit(1)
	}

	rest := parts[1]
	if !strings.Contains(rest, "/") {
		rest = rest + "/"
	}
	scheme := parts[0]
	port := "80"
	if scheme == "https" {
		port = "443"
	}
	host, path, _ := strings.Cut(rest, "/")
	proxyHost, proxyPort := getProxyForScheme(scheme)
	instance := &URL{Scheme: scheme, Port: port, Host: host, Path: "/" + path, ProxyHost: proxyHost, ProxyPort: proxyPort, ResponseHeaders: make(map[string]string)}
	return instance
}

func (u *URL) Request() string {
	var dialHost, dialPort string
	var requestLine string

	if u.ProxyHost != "" {
		dialHost = u.ProxyHost
		dialPort = u.ProxyPort
		slog.Debug("using proxy", "host", dialHost, "port", dialPort)
		requestLine = fmt.Sprintf("GET %s://%s%s HTTP/1.0", u.Scheme, u.Host, u.Path)
	} else {
		dialHost = u.Host
		dialPort = u.Port
		requestLine = fmt.Sprintf("GET %s HTTP/1.0", u.Path)
	}

	address := net.JoinHostPort(dialHost, dialPort)
	var conn net.Conn
	var err error
	if u.Scheme == "http" {
		conn, err = net.Dial("tcp", address)
	} else {
		conn, err = tls.Dial("tcp", address, nil)
	}
	if err != nil {
		slog.Error("connection error", "address", address, "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.Error("failed to close connection", "error", err)
		}
	}()

	lines := []string{
		requestLine,
		fmt.Sprintf("Host: %s", u.Host),
		"",
		"",
	}
	request := strings.Join(lines, "\r\n")
	_, err = fmt.Fprint(conn, request)
	if err != nil {
		slog.Error("error when sending request", "error", err)
		os.Exit(1)
	}

	reader := bufio.NewReader(conn)
	line, err := readLine(reader)
	if err != nil {
		slog.Error("could not read from connection", "error", err)
		os.Exit(1)
	}

	statusline := strings.Split(line, " ")
	if len(statusline) < 3 {
		slog.Error("unexpected statusline", "statusline", statusline)
		os.Exit(1)
	}

	version := statusline[0]
	status := statusline[1]
	explanation := statusline[2]
	slog.Debug("received statusline", "version", version, "status", status, "explanation", explanation)

	// Read headers
	for {
		line, err = readLine(reader)
		if err != nil {
			slog.Error("Could not read headers", "error", err)
			os.Exit(1)
		}

		if line == "" {
			break
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) < 2 {
			slog.Error("invalid header", "header", line)
			continue
		}

		key := strings.ToLower(parts[0])
		value := strings.TrimSpace(parts[1])
		u.ResponseHeaders[key] = value
	}

	bodyBytes, err := io.ReadAll(reader)
	if err != nil {
		slog.Error("could not read body", "error", err)
		os.Exit(1)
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

func getProxyForScheme(scheme string) (host, port string) {
	var proxyURL string

	if scheme == "http" {
		proxyURL = os.Getenv("HTTP_PROXY")
		if proxyURL == "" {
			proxyURL = os.Getenv("http_proxy")
		}
	}

	if proxyURL == "" {
		return "", ""
	}

	// Strip scheme prefix (e.g., "http://")
	if idx := strings.Index(proxyURL, "://"); idx != -1 {
		proxyURL = proxyURL[idx+3:]
	}

	i := strings.LastIndex(proxyURL, ":")

	if i == -1 {
		slog.Error("unknown proxy", "scheme", scheme, "proxy", proxyURL)
		return "", ""
	}

	return proxyURL[:i], proxyURL[i+1:]
}
