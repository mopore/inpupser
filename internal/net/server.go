package net

import (
	"log"
	"net"
	"sync"
)

const ServerPort = ":9000"

type Server struct {
	listener net.Listener
	clients  map[net.Conn]string
	mu       sync.RWMutex
	incoming chan Message
	quit     chan struct{}
	username string
}

func NewServer() *Server {
	return &Server{
		clients:  make(map[net.Conn]string),
		incoming: make(chan Message, 100),
		quit:     make(chan struct{}),
	}
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", ServerPort)
	if err != nil {
		return err
	}
	s.listener = ln

	go s.acceptLoop()
	return nil
}

func (s *Server) SetUsername(name string) {
	s.username = name
}

func (s *Server) Username() string {
	return s.username
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				log.Println("server accept:", err)
				continue
			}
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	reader := NewMessageReader(conn)

	for {
		msg, err := reader.Read()
		if err != nil {
			s.removeClient(conn)
			conn.Close()
			return
		}

		if msg.Type == MsgTypeJoin {
			s.mu.Lock()
			s.clients[conn] = msg.User
			s.mu.Unlock()
		}

		s.incoming <- msg
		s.broadcast(msg, conn)
	}
}

func (s *Server) removeClient(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if user, ok := s.clients[conn]; ok {
		delete(s.clients, conn)
		leaveMsg := Message{Type: MsgTypeLeave, User: user}
		s.incoming <- leaveMsg
		go s.broadcast(leaveMsg, nil)
	}
}

func (s *Server) broadcast(msg Message, exclude net.Conn) {
	data, err := EncodeMessage(msg)
	if err != nil {
		log.Println("broadcast encode:", err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for conn := range s.clients {
		if conn == exclude {
			continue
		}
		go func(c net.Conn) {
			c.Write(data)
		}(conn)
	}
}

func (s *Server) Incoming() <-chan Message {
	return s.incoming
}

func (s *Server) Send(msg Message) {
	s.broadcast(msg, nil)
}

func (s *Server) ClientCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.clients)
}

func (s *Server) Stop() {
	close(s.quit)
	if s.listener != nil {
		s.listener.Close()
	}

	s.mu.Lock()
	for conn := range s.clients {
		conn.Close()
	}
	s.mu.Unlock()
}
