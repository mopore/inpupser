package actor

import (
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/mopore/go_playground/raylib/fstemplate/internal/net"
	"github.com/mopore/go_playground/raylib/fstemplate/internal/ui"
)

type clientState int

const (
	clientStateIP clientState = iota
	clientStateConnecting
	clientStateUsername
	clientStateError
)

type ClientActor struct {
	client    *net.Client
	state     clientState
	ipInput   *ui.TextInput
	nameInput *ui.TextInput
	errMsg    string
	requests  []ActorRequest
	w, h      int32
}

func NewClientActor() *ClientActor {
	return &ClientActor{
		client:    net.NewClient(),
		ipInput:   ui.NewTextInput(15, fontSize),
		nameInput: ui.NewTextInput(15, fontSize),
	}
}

func (c *ClientActor) Init(w int32, h int32) {
	c.w, c.h = w, h
}

func (c *ClientActor) ReadInput() {
	switch c.state {
	case clientStateIP:
		c.ipInput.Update()
	case clientStateUsername:
		c.nameInput.Update()
	case clientStateError:
		if rl.IsKeyPressed(rl.KeyEnter) {
			c.state = clientStateIP
			c.ipInput.Reset()
			c.errMsg = ""
		}
	}
}

func (c *ClientActor) UpdateState() []ActorRequest {
	if len(c.requests) > 0 {
		reqs := c.requests
		c.requests = nil
		return reqs
	}

	switch c.state {
	case clientStateIP:
		if c.ipInput.Submitted() {
			c.state = clientStateConnecting
			go c.connect(c.ipInput.Text())
		}
	case clientStateUsername:
		if c.nameInput.Submitted() {
			c.client.SetUsername(c.nameInput.Text())
			if err := c.client.SendJoin(); err != nil {
				log.Println("send join:", err)
			}
			return []ActorRequest{SwitchToChatRequest{Client: c.client}}
		}
	}

	return nil
}

func (c *ClientActor) connect(addr string) {
	if err := c.client.Connect(addr); err != nil {
		c.errMsg = err.Error()
		c.state = clientStateError
		return
	}
	c.state = clientStateUsername
	c.nameInput.SetActive(true)
}

func (c *ClientActor) Render(w int32, h int32) {
	title := "Client Mode"
	titleW := rl.MeasureText(title, fontSize*2)
	rl.DrawText(title, (w-titleW)/2, 50, fontSize*2, rl.White)

	switch c.state {
	case clientStateIP:
		label := "Enter server IP:"
		labelW := rl.MeasureText(label, fontSize)
		rl.DrawText(label, (w-labelW)/2, h/2-50, fontSize, rl.White)
		c.ipInput.Render((w-200)/2, h/2, rl.Yellow)

	case clientStateConnecting:
		text := "Connecting..."
		textW := rl.MeasureText(text, fontSize)
		rl.DrawText(text, (w-textW)/2, h/2, fontSize, rl.Yellow)

	case clientStateUsername:
		label := "Enter username:"
		labelW := rl.MeasureText(label, fontSize)
		rl.DrawText(label, (w-labelW)/2, h/2-50, fontSize, rl.White)
		c.nameInput.Render((w-200)/2, h/2, rl.Yellow)

	case clientStateError:
		errText := "Error: " + c.errMsg
		errW := rl.MeasureText(errText, fontSize)
		rl.DrawText(errText, (w-errW)/2, h/2, fontSize, rl.Red)

		hint := "[Enter] to retry"
		hintW := rl.MeasureText(hint, fontSize)
		rl.DrawText(hint, (w-hintW)/2, h/2+50, fontSize, rl.Gray)
	}
}
