package net

import (
	"fmt"
	"net"
	"time"
)

const ConnectTimeout = 5 * time.Second

type Client struct {
	conn     net.Conn
	incoming chan Message
	quit     chan struct{}
	username string
}

func NewClient() *Client {
	return &Client{
		incoming: make(chan Message, 100),
		quit:     make(chan struct{}),
	}
}

func (c *Client) Connect(addr string) error {
	conn, err := net.DialTimeout("tcp", addr+ServerPort, ConnectTimeout)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	c.conn = conn

	go c.readLoop()
	return nil
}

func (c *Client) SetUsername(name string) {
	c.username = name
}

func (c *Client) Username() string {
	return c.username
}

func (c *Client) readLoop() {
	reader := NewMessageReader(c.conn)

	for {
		select {
		case <-c.quit:
			return
		default:
		}

		msg, err := reader.Read()
		if err != nil {
			close(c.incoming)
			return
		}
		c.incoming <- msg
	}
}

func (c *Client) Incoming() <-chan Message {
	return c.incoming
}

func (c *Client) Send(msg Message) error {
	data, err := EncodeMessage(msg)
	if err != nil {
		return err
	}
	_, err = c.conn.Write(data)
	return err
}

func (c *Client) SendJoin() error {
	return c.Send(Message{Type: MsgTypeJoin, User: c.username})
}

func (c *Client) SendChat(text string) error {
	return c.Send(Message{Type: MsgTypeChat, User: c.username, Text: text})
}

func (c *Client) Close() {
	close(c.quit)
	if c.conn != nil {
		c.conn.Close()
	}
}
