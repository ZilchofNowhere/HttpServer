package request

import (
	"fmt"
	"httpclient/internal/headers"
	"io"
	"strconv"
	"strings"
)

const (
	bufSize   = 1024
	separator = "\r\n"
)

// ParserState enum
type ParserState string

const (
	INITIALIZED     ParserState = "init"
	PARSING_HEADERS ParserState = "parsingHeaders"
	PARSING_BODY    ParserState = "parsingBody"
	DONE            ParserState = "done"
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	State       ParserState
}

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

func (r *Request) parse(data []byte) (readBytes int, err error) {
	switch r.State {
	case INITIALIZED:
		requestLine, readBytes, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		}

		if readBytes == 0 {
			return readBytes, nil
		}

		r.RequestLine = *requestLine
		r.State = PARSING_HEADERS
		return readBytes, nil

	case PARSING_HEADERS:
		n, done, err := r.Headers.ParseSingle(data)
		if done {
			if r.Headers.Get("content-length") == "" {
				r.State = DONE
				return n, nil
			}
			r.State = PARSING_BODY
			return n, nil
		}
		if err != nil {
			return readBytes, err
		}

		if n == 0 {
			return readBytes, nil
		}

		readBytes += n
		return readBytes, nil

	case PARSING_BODY:
		contentLength, err := strconv.Atoi(r.Headers.Get("content-length"))
		if err != nil {
			return 0, err
		}
		
		currentBodySize := len(r.Body)
		newSize := currentBodySize + len(data)
		
		if newSize > contentLength {
			return 0, fmt.Errorf("Body size exceeds Content-Length")
		} else if newSize < contentLength {
			r.Body = append(r.Body, data...)
			return len(data), nil
		} else if newSize == contentLength {
			r.Body = append(r.Body, data...)
			r.State = DONE
			return len(data), nil
		}
		return readBytes, nil

	case DONE:
		return 0, fmt.Errorf("Trying to read data in a done state")

	default:
		return 0, fmt.Errorf("Unknown state")
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	data := make([]byte, bufSize)
	readBytes := 0
	// flag := false

	request := &Request{
		Headers: *headers.NewHeaders(),
		State:   INITIALIZED,
	}

	// it only works with curl when parsing and reading are in this order, you may dig deeper into why it is so
	for request.State != DONE {
		if readBytes > 0 {
			// parsing from the start of the buffer until the point we read
			p, err := request.parse(data[:readBytes])
			if err != nil {
				return nil, err
			}

			// var contentLength int
			// if !flag {
			// 	if key := request.Headers.Get("content-length"); key != "" {
			// 		contentLength, err = strconv.Atoi(key)
			// 		if err != nil {
			// 			return nil, fmt.Errorf("Cannot convert content-length to integer")
			// 		}
			// 		flag = true
			// 	}
			// }

			// if we manage to successfully parse sth (bcoz that's the only case where p != 0)
			if p > 0 {
				data = data[p:] // remove the parsed part from the buffer
				readBytes -= p  // remove the parsed bytes from the total
				// if request.State == PARSING_BODY { // so that we can keep count of whether we match the Content-Length
				// 	contentLength -= p
				// }
				continue
			}
		}

		// reading data into the buffer from the point where we left off reading
		read, err := reader.Read(data[readBytes:])
		if err == io.EOF {
			if request.State == PARSING_BODY {
				return nil, fmt.Errorf("Unexpected EOF: incomplete body received")
			}
			request.State = DONE
			break
		} else if err != nil {
			return nil, err
		}
		// adding the recently read byte count to the total
		readBytes += read

	}

	return request, nil
}

func parseRequestLine(request string) (*RequestLine, int, error) {
	line, _, ok := strings.Cut(request, separator)
	if !ok {
		return nil, 0, nil
	}

	requestLine := RequestLine{
		Method:        "",
		RequestTarget: "",
		HttpVersion:   "",
	}
	items := strings.Split(line, " ")
	if len(items) != 3 {
		return nil, 0, fmt.Errorf("Request doesn't have the correct number of arguments")
	}

	http, version, ok := strings.Cut(items[2], "/")
	if !ok || http != "HTTP" || version != "1.1" {
		return nil, 0, fmt.Errorf("Faulty HTTP version string")
	}

	if strings.ContainsFunc(items[0], func(r rune) bool {
		return r > 'Z' || r < 'A'
	}) {
		return nil, 0, fmt.Errorf("Badly capitalized method")
	}

	if items[1][0] != '/' {
		return nil, 0, fmt.Errorf("Invalid request target")
	}

	requestLine.Method = items[0]
	requestLine.RequestTarget = items[1]
	requestLine.HttpVersion = version

	return &requestLine, len(line) + len(separator), nil
}
