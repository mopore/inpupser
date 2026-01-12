package render

import (
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/mopore/go_playground/raylib/fstemplate/internal/actor"
	"github.com/mopore/go_playground/raylib/fstemplate/internal/resolution"
)

func RenderLoop(res resolution.Resolution) {
	w := res.DrawWidth
	h := res.DrawHeight - res.DrawOffsetY

	var currentActor actor.Actor = actor.NewModeSelectActor()
	currentActor.Init(w, h)

	for !rl.WindowShouldClose() {
		if rl.IsKeyPressed(rl.KeyQ) {
			break
		}

		currentActor.ReadInput()

		quitApp := false
		if reqs := currentActor.UpdateState(); reqs != nil {
			for _, r := range reqs {
				switch t := r.(type) {
				case actor.QuitActorRequest:
					log.Println("RenderLoop: quit request, reason:", r.Reason())
					quitApp = true

				case actor.SwitchToServerRequest:
					currentActor = actor.NewServerActor()
					currentActor.Init(w, h)

				case actor.SwitchToClientRequest:
					currentActor = actor.NewClientActor()
					currentActor.Init(w, h)

				case actor.SwitchToChatRequest:
					currentActor = actor.NewChatActor(t.Server, t.Client)
					currentActor.Init(w, h)

				default:
					log.Printf("RenderLoop: unknown ActorRequest %T", t)
				}
			}
		}
		if quitApp {
			break
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		currentActor.Render(w, h)
		rl.EndDrawing()
	}
}
