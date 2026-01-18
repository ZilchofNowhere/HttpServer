package main

// TODO: fix the last part (video endpoint and also the chunked part is probably not working right idk)

import (
	"crypto/sha256"
	"fmt"
	"httpclient/internal/headers"
	"httpclient/internal/request"
	"httpclient/internal/response"
	"httpclient/internal/server"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

const port = 42069

func hashToStr(data []byte) (out string) {
	for _, c := range data {
		out += fmt.Sprintf("%02x", c)
	}
	return
}

func handler(w response.Writer, req *request.Request) (err *server.HandlerError) {
	h := headers.NewHeaders()
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		err = &server.HandlerError{
			StatusCode:  response.BAD_REQUEST,
			ContentType: "text/html",
			Message:     "<html>\n\t<head>\n\t\t<title>400 Bad Request</title>\n\t</head>\n\t<body>\n\t\t<h1>Bad Request</h1>\n\t\t<p>Your request honestly kinda sucked.</p>\n\t</body>\n</html>\n",
		}
		err.Write(w)
	case "/myproblem":
		err = &server.HandlerError{
			StatusCode:  response.SERVER_ERROR,
			ContentType: "text/html",
			Message:     "<html>\n\t<head>\n\t\t<title>500 Internal Server Error</title>\n\t</head>\n\t<body>\n\t\t<h1>Internal Server Error</h1>\n\t\t<p>Okay, you know what? This is on me.</p>\n\t</body>\n</html>\n",
		}
		err.Write(w)
	case "/video":
		videoData, er := os.ReadFile("./assets/vim.mp4")
		if er != nil {
			err = &server.HandlerError{
				StatusCode:  response.SERVER_ERROR,
				ContentType: "text/plain",
				Message:     "Couldn't open the video file.",
			}
			return
		}
		h.Replace("Content-Type", "video/mp4")
		h.Replace("Connection", "close")
		h.Replace("Content-Length", strconv.Itoa(len(videoData)))
		w.WriteStatusLine(response.OK)
		w.WriteHeader(h)
		w.WriteBody(videoData)
		return

	default:
		if after, ok := strings.CutPrefix(req.RequestLine.RequestTarget, "/httpbin/stream/"); ok {
			length, er := strconv.Atoi(after)
			if er != nil {
				log.Fatal(er.Error())
				return
			}
			h.Set("Transfer-Encoding", "Chunked")
			h.Set("Connection", "close")
			h.Set("Content-Type", "text/plain")
			h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
			h.Delete("Content-Length")

			resp, er := http.Get(fmt.Sprintf("http://httpbin.org/stream/%d", length))
			if er != nil {
				err = &server.HandlerError{
					StatusCode:  response.SERVER_ERROR,
					ContentType: "text/html",
				}
				err.Write(w)
				return
			}
			w.WriteStatusLine(response.OK)
			w.WriteHeader(h)
			fullBody := make([]byte, 0)
			// can be abstracted away to the response.Writer.WriteChunkedData(p []byte) function
			for {
				data := make([]byte, 32)
				n, er := resp.Body.Read(data)
				if er != nil {
					// if errors.Is(er, io.EOF) {
					// 	break
					// }
					// log.Fatal(er.Error())
					// return
					break
				}
				body := fmt.Sprintf("%X\r\n%s\r\n", n, data[:n])
				fullBody = append(fullBody, data[:n]...)
				w.WriteBody([]byte(body))
			}
			w.WriteBody([]byte("0\r\n\r\n"))
			trailers := headers.NewHeaders()
			sum := sha256.Sum256(fullBody)
			trailers.Set("X-Content-SHA256", hashToStr(sum[:]))
			trailers.Set("X-Content-Length", strconv.Itoa(len(fullBody)))
			w.WriteHeader(trailers)
			return

		} else {
			msg := "<html>\n\t<head>\n\t\t<title>200 OK</title>\n\t</head>\n\t<body>\n\t\t<h1>Success!</h1>\n\t\t<p>Your request was an absolute banger.</p>\n\t</body>\n</html>\n"
			w.WriteStatusLine(response.OK)
			h.Replace("content-type", "text/html")
			h.Replace("content-length", fmt.Sprintf("%d", len(msg)))
			h.Replace("connection", "close")
			w.WriteHeader(h)
			w.Write([]byte(msg))
		}
	}
	return
}

func main() {
	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
