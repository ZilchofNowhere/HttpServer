package server

import (
	"bytes"
	"httpclient/internal/request"
	"httpclient/internal/response"
	"log"
	"net"
	"strconv"
)

type Server struct {
	port     int
	listener net.Listener
	handler  Handler
	isOpen   bool
}

type HandlerError struct {
	StatusCode  response.StatusCode
	ContentType string
	Message     string
}

func (err *HandlerError) Write(w response.Writer) {
	w.WriteStatusLine(err.StatusCode)
	headers := w.SetHeaders(err.ContentType, len(err.Message))
	w.WriteHeader(headers)
	w.WriteBody([]byte(err.Message))
}

func (err *HandlerError) Error() string {
	return strconv.Itoa(int(err.StatusCode)) + " " + err.Message
}

type Handler func(w response.Writer, req *request.Request) *HandlerError

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}
	server := &Server{
		port:     port,
		listener: listener,
		handler:  handler,
		isOpen:   true,
	}

	go server.listen()

	return server, nil
}

func (s *Server) listen() {
	for s.isOpen {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	buf := bytes.NewBuffer([]byte{})
	w := response.Writer{
		Conn: conn,
		Data: buf,
	}
	req, err := request.RequestFromReader(conn)
	if err != nil {
		hErr := HandlerError{
			StatusCode: response.BAD_REQUEST,
			Message:    err.Error(),
		}
		hErr.Write(w)
		_, err = conn.Write(w.Data.Bytes())
		if err != nil {
			log.Fatal(err.Error())
			return
		}
		return
	}

	var handlerError *HandlerError = s.handler(w, req)
	if handlerError != nil {
		_, err = conn.Write(w.Data.Bytes())
		if err != nil {
			log.Fatal(err.Error())
			return
		}
		return
	}

	// _, err = conn.Write(w.Data.Bytes())
	// if err != nil {
	// 	log.Fatal(err.Error())
	// 	return
	// }
}

func (s *Server) Close() error {
	s.isOpen = false
	return s.listener.Close()
}
