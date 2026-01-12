package actor

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	fontSize = 30
)

type ModeSelectActor struct {
	switchToServer bool
	switchToClient bool
}

func NewModeSelectActor() *ModeSelectActor {
	return &ModeSelectActor{}
}

func (m *ModeSelectActor) Init(w int32, h int32) {}

func (m *ModeSelectActor) ReadInput() {
	if rl.IsKeyPressed(rl.KeyS) {
		m.switchToServer = true
	}
	if rl.IsKeyPressed(rl.KeyC) {
		m.switchToClient = true
	}
}

func (m *ModeSelectActor) UpdateState() []ActorRequest {
	if m.switchToServer {
		return []ActorRequest{SwitchToServerRequest{}}
	}
	if m.switchToClient {
		return []ActorRequest{SwitchToClientRequest{}}
	}
	return nil
}

func (m *ModeSelectActor) Render(w int32, h int32) {
	title := "inpupser"
	titleW := rl.MeasureText(title, fontSize*2)
	rl.DrawText(title, (w-titleW)/2, h/4, fontSize*2, rl.White)

	instructions := "[S] Start Server    [C] Connect as Client    [Q] Quit"
	instW := rl.MeasureText(instructions, fontSize)
	rl.DrawText(instructions, (w-instW)/2, h/2, fontSize, rl.Gray)
}
