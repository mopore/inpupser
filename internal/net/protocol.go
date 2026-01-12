package net

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

const (
	MsgTypeJoin  = "join"
	MsgTypeChat  = "chat"
	MsgTypeLeave = "leave"
)

type Message struct {
	Type string `json:"type"`
	User string `json:"user"`
	Text string `json:"text"`
}

func EncodeMessage(m Message) ([]byte, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode message: %w", err)
	}
	return append(data, '\n'), nil
}

func DecodeMessage(data []byte) (Message, error) {
	var m Message
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("decode message: %w", err)
	}
	return m, nil
}

type MessageReader struct {
	scanner *bufio.Scanner
}

func NewMessageReader(r io.Reader) *MessageReader {
	return &MessageReader{scanner: bufio.NewScanner(r)}
}

func (mr *MessageReader) Read() (Message, error) {
	if !mr.scanner.Scan() {
		if err := mr.scanner.Err(); err != nil {
			return Message{}, err
		}
		return Message{}, io.EOF
	}
	return DecodeMessage(mr.scanner.Bytes())
}
