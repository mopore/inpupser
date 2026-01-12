package actor

import (
	"github.com/mopore/go_playground/raylib/fstemplate/internal/net"
)

type ActorRequest interface {
	Reason() string
}

type QuitActorRequest struct {
	reason string
}

func (q QuitActorRequest) Reason() string {
	return q.reason
}

func NewQuitActorRequest(reason string) QuitActorRequest {
	return QuitActorRequest{reason: reason}
}

type SwitchToServerRequest struct{}

func (SwitchToServerRequest) Reason() string { return "switch to server mode" }

type SwitchToClientRequest struct{}

func (SwitchToClientRequest) Reason() string { return "switch to client mode" }

type SwitchToChatRequest struct {
	Server *net.Server
	Client *net.Client
}

func (SwitchToChatRequest) Reason() string { return "switch to chat" }

type Actor interface {
	Init(w int32, h int32)
	ReadInput()
	UpdateState() []ActorRequest
	Render(w int32, h int32)
}
