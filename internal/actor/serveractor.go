package actor

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/mopore/go_playground/raylib/fstemplate/internal/net"
	"github.com/mopore/go_playground/raylib/fstemplate/internal/ui"
)

type serverState int

const (
	serverStateWaiting serverState = iota
	serverStateUsername
)

type ServerActor struct {
	server   *net.Server
	localIP  string
	state    serverState
	input    *ui.TextInput
	requests []ActorRequest
	w, h     int32
}

func NewServerActor() *ServerActor {
	return &ServerActor{
		server: net.NewServer(),
		input:  ui.NewTextInput(15, fontSize),
	}
}

func (s *ServerActor) Init(w int32, h int32) {
	s.w, s.h = w, h

	if err := s.server.Start(); err != nil {
		s.requests = append(s.requests, NewQuitActorRequest("server start failed: "+err.Error()))
		return
	}

	ip, err := net.GetLocalIP()
	if err != nil {
		s.localIP = "unknown"
	} else {
		s.localIP = ip
	}
}

func (s *ServerActor) ReadInput() {
	switch s.state {
	case serverStateWaiting:
		if rl.IsKeyPressed(rl.KeyEnter) {
			s.state = serverStateUsername
		}
	case serverStateUsername:
		s.input.Update()
	}
}

func (s *ServerActor) UpdateState() []ActorRequest {
	if len(s.requests) > 0 {
		reqs := s.requests
		s.requests = nil
		return reqs
	}

	if s.state == serverStateUsername && s.input.Submitted() {
		s.server.SetUsername(s.input.Text())
		return []ActorRequest{SwitchToChatRequest{Server: s.server}}
	}

	return nil
}

func (s *ServerActor) Render(w int32, h int32) {
	title := "Server Mode"
	titleW := rl.MeasureText(title, fontSize*2)
	rl.DrawText(title, (w-titleW)/2, 50, fontSize*2, rl.White)

	ipText := "Your IP: " + s.localIP + ":9000"
	ipW := rl.MeasureText(ipText, fontSize)
	rl.DrawText(ipText, (w-ipW)/2, 150, fontSize, rl.Green)

	clientText := "Clients connected: " + string(rune('0'+s.server.ClientCount()))
	if s.server.ClientCount() > 9 {
		clientText = "Clients connected: " + itoa(s.server.ClientCount())
	}
	clientW := rl.MeasureText(clientText, fontSize)
	rl.DrawText(clientText, (w-clientW)/2, 200, fontSize, rl.Gray)

	switch s.state {
	case serverStateWaiting:
		hint := "[Enter] to continue to username"
		hintW := rl.MeasureText(hint, fontSize)
		rl.DrawText(hint, (w-hintW)/2, h/2, fontSize, rl.Gray)
	case serverStateUsername:
		label := "Enter username:"
		labelW := rl.MeasureText(label, fontSize)
		rl.DrawText(label, (w-labelW)/2, h/2-50, fontSize, rl.White)
		s.input.Render((w-200)/2, h/2, rl.Yellow)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}
