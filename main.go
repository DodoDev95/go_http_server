package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	// "math"
	"net"
	// "strings"
	// "os"
	// "io"
)

func findHeaderEnd(data []byte) int {
	for i := 0; i < len(data)-3; i++ {
		if data[i] == '\r' && data[i+1] == '\n' && data[i+2] == '\r' && data[i+3] == '\n' {
			return i + 4
		}
	}
	return -1
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 4096)
	reqBuffer := make([]byte, 0, 8192)

	for {
		// Read more bytes from the TCP stream
		n, err := conn.Read(buf)
		if err != nil {
			log.Println("Error reading:", err)
			return
		}
		reqBuffer = append(reqBuffer, buf[:n]...)

		// Try to parse/handle as many complete requests as we already have buffered
		for {
			headerEnd := findHeaderEnd(reqBuffer)
			if headerEnd == -1 {
				// need more bytes for headers
				break
			}

			contentLength := 0
			shouldClose := false

			// Parse header lines (convert only the header portion to string)
			headersText := string(reqBuffer[:headerEnd])
			lines := strings.SplitSeq(headersText, "\r\n")

			for line := range lines {
				if line == "" {
					break
				}

				name, value, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}

				name = strings.ToLower(strings.TrimSpace(name))
				value = strings.TrimSpace(value)

				if name == "transfer-encoding" && strings.Contains(strings.ToLower(value), "chunked") {
					conn.Write([]byte(
						"HTTP/1.1 501 Not Implemented\r\n" +
							"Content-Length: 0\r\n" +
							"Connection: close\r\n" +
							"\r\n",
					))
					return
				}

				if name == "content-length" {
					cl, err := strconv.Atoi(value)
					if err != nil || cl < 0 {
						conn.Write([]byte(
							"HTTP/1.1 400 Bad Request\r\n" +
								"Content-Length: 0\r\n" +
								"Connection: close\r\n" +
								"\r\n",
						))
						return
					}
					contentLength = cl
				}

				if name == "connection" && strings.Contains(strings.ToLower(value), "close") {
					shouldClose = true
				}
			}

			totalLength := headerEnd + contentLength
			if len(reqBuffer) < totalLength {
				// headers are complete but body is not complete yet
				break
			}

			// We have one full request (headers + body)
			body := append([]byte(nil), reqBuffer[headerEnd:totalLength]...)

			var respBody []byte
			if len(body) > 0 {
				respBody = body
			} else {
				respBody = []byte("Hello, World!")
			}

			if shouldClose {
				fmt.Fprintf(conn,

					"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n",
					len(respBody))
				conn.Write(respBody)
				return
			}

			fmt.Fprintf(conn,

				"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n",
				len(respBody))
			conn.Write(respBody)

			reqBuffer = reqBuffer[totalLength:]

		}
	}
}

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go handleConnection(conn)
	}

}
