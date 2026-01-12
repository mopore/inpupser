package actor

import (
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/mopore/go_playground/raylib/fstemplate/internal/net"
	"github.com/mopore/go_playground/raylib/fstemplate/internal/ui"
)

type ChatActor struct {
	server    *net.Server
	client    *net.Client
	chatView  *ui.ChatView
	input     *ui.TextInput
	wantsQuit bool
	w, h      int32
}

func NewChatActor(server *net.Server, client *net.Client) *ChatActor {
	return &ChatActor{
		server:   server,
		client:   client,
		chatView: ui.NewChatView(fontSize),
		input:    ui.NewTextInput(200, fontSize),
	}
}

func (c *ChatActor) Init(w int32, h int32) {
	c.w, c.h = w, h
}

func (c *ChatActor) ReadInput() {
	if c.input.Text() == "" && rl.IsKeyPressed(rl.KeyQ) {
		c.wantsQuit = true
		return
	}
	c.input.Update()
}

func (c *ChatActor) UpdateState() []ActorRequest {
	if c.wantsQuit {
		return []ActorRequest{NewQuitActorRequest("user quit from chat")}
	}

	c.pollMessages()

	if c.input.Submitted() {
		text := c.input.Text()
		c.sendMessage(text)
		c.input.Clear()
		c.input.SetActive(true)
	}

	return nil
}

func (c *ChatActor) pollMessages() {
	var incoming <-chan net.Message
	if c.server != nil {
		incoming = c.server.Incoming()
	} else if c.client != nil {
		incoming = c.client.Incoming()
	}

	for {
		select {
		case msg, ok := <-incoming:
			if !ok {
				return
			}
			c.chatView.AddMessage(msg)
		default:
			return
		}
	}
}

func (c *ChatActor) sendMessage(text string) {
	if c.server != nil {
		msg := net.Message{
			Type: net.MsgTypeChat,
			User: c.server.Username(),
			Text: text,
		}
		c.server.Send(msg)
		c.chatView.AddMessage(msg)
	} else if c.client != nil {
		if err := c.client.SendChat(text); err != nil {
			log.Println("send chat:", err)
		}
		msg := net.Message{
			Type: net.MsgTypeChat,
			User: c.client.Username(),
			Text: text,
		}
		c.chatView.AddMessage(msg)
	}
}

func (c *ChatActor) Render(w int32, h int32) {
	var modeText string
	if c.server != nil {
		modeText = "Server - " + c.server.Username() + " - " + itoa(c.server.ClientCount()) + " clients"
	} else {
		modeText = "Client - " + c.client.Username()
	}
	rl.DrawText(modeText, 20, 10, fontSize, rl.Gray)

	chatY := int32(50)
	chatH := h - 120
	c.chatView.Render(20, chatY, w-40, chatH)

	inputY := h - 50
	rl.DrawText("> ", 20, inputY, fontSize, rl.White)
	c.input.Render(50, inputY, rl.Yellow)
}
