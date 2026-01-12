package ui

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/mopore/go_playground/raylib/fstemplate/internal/net"
)

const maxMessages = 100

type ChatView struct {
	messages []net.Message
	fontSize int32
	lineH    int32
}

func NewChatView(fontSize int32) *ChatView {
	return &ChatView{
		messages: make([]net.Message, 0, maxMessages),
		fontSize: fontSize,
		lineH:    fontSize + 4,
	}
}

func (c *ChatView) AddMessage(msg net.Message) {
	if len(c.messages) >= maxMessages {
		copy(c.messages, c.messages[1:])
		c.messages = c.messages[:maxMessages-1]
	}
	c.messages = append(c.messages, msg)
}

func (c *ChatView) Render(x, y, w, h int32) {
	visibleLines := h / c.lineH
	startIdx := 0
	if int32(len(c.messages)) > visibleLines {
		startIdx = len(c.messages) - int(visibleLines)
	}

	for i, msg := range c.messages[startIdx:] {
		lineY := y + int32(i)*c.lineH
		var text string
		var color rl.Color

		switch msg.Type {
		case net.MsgTypeJoin:
			text = msg.User + " joined"
			color = rl.Green
		case net.MsgTypeLeave:
			text = msg.User + " left"
			color = rl.Gray
		case net.MsgTypeChat:
			text = msg.User + ": " + msg.Text
			color = rl.White
		}

		rl.DrawText(text, x, lineY, c.fontSize, color)
	}
}

func (c *ChatView) Clear() {
	c.messages = c.messages[:0]
}
