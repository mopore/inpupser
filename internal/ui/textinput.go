package ui

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type TextInput struct {
	text      string
	maxLen    int
	fontSize  int32
	active    bool
	submitted bool
}

func NewTextInput(maxLen int, fontSize int32) *TextInput {
	return &TextInput{
		maxLen:   maxLen,
		fontSize: fontSize,
		active:   true,
	}
}

func (t *TextInput) Update() {
	if !t.active {
		return
	}

	for {
		char := rl.GetCharPressed()
		if char == 0 {
			break
		}
		if len(t.text) < t.maxLen {
			t.text += string(char)
		}
	}

	if rl.IsKeyPressed(rl.KeyBackspace) && len(t.text) > 0 {
		t.text = t.text[:len(t.text)-1]
	}

	if rl.IsKeyPressed(rl.KeyEnter) && len(t.text) > 0 {
		t.submitted = true
		t.active = false
	}
}

func (t *TextInput) Render(x, y int32, color rl.Color) {
	displayText := t.text
	if t.active && int(rl.GetTime()*2)%2 == 0 {
		displayText += "_"
	}
	rl.DrawText(displayText, x, y, t.fontSize, color)
}

func (t *TextInput) Text() string {
	return t.text
}

func (t *TextInput) Submitted() bool {
	return t.submitted
}

func (t *TextInput) Reset() {
	t.text = ""
	t.submitted = false
	t.active = true
}

func (t *TextInput) Clear() {
	t.text = ""
	t.submitted = false
}

func (t *TextInput) SetActive(active bool) {
	t.active = active
}

func (t *TextInput) IsActive() bool {
	return t.active
}
