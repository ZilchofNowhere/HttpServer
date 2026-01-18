package response

import (
	"bytes"
	"httpclient/internal/headers"
	"net"
	"strconv"
)

const separator = "\r\n"

type StatusCode int

const (
	OK           StatusCode = 200
	BAD_REQUEST  StatusCode = 400
	SERVER_ERROR StatusCode = 500
)

type Writer struct {
	Conn       net.Conn
	Data       *bytes.Buffer
	StatusLine []byte
	Headers    headers.Headers
	Body       []byte
}

func (w *Writer) Write(data []byte) (int, error) {
	n, err := w.Conn.Write(data)
	return n, err
}

func (w *Writer) SetHeaders(contentType string, contentLength int) *headers.Headers {
	headers := headers.NewHeaders()
	headers.Replace("connection", "close")
	headers.Replace("content-length", strconv.Itoa(contentLength))
	headers.Replace("content-type", contentType)
	w.Headers = *headers
	return headers
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) (int, error) {
	statusLine := "HTTP/1.1 " + strconv.Itoa(int(statusCode)) + " "

	switch statusCode {
	case OK:
		statusLine += "OK"
	case BAD_REQUEST:
		statusLine += "Bad Request"
	case SERVER_ERROR:
		statusLine += "Internal Server Error"
	}

	n, err := w.Write([]byte(statusLine + separator))
	return n, err
}

func (w *Writer) WriteBody(data []byte) (int, error) {
	n, err := w.Write(data)
	return n, err
}

func (w *Writer) WriteHeader(h *headers.Headers) error {
	h.ForEach(func(key, value string) {
		w.Write([]byte(key + ": " + value + separator))
	})
	_, err := w.Write([]byte(separator))
	return err
}

// func (w *Writer) WriteChunkedBody(p []byte) (int, error) {

// }

// func (w *Writer) WriteChunkedBodyDone() (int, error) {

// }
