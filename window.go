package begonia

import (
	"context"
	"hash/fnv"
	"strconv"

	"github.com/moriyoshi/gpui-go/client"
	"github.com/moriyoshi/gpui-go/scene"
	"github.com/moriyoshi/gpui-go/tw"
)

type WindowOptions struct {
	Title  string
	Width  int
	Height int
}

type Window struct {
	app        *App
	options    *WindowOptions
	gpuiWindow *client.Window
	root       View
	events     map[uint64]func(*client.Event) // element id -> closure from the latest render
	handlers   map[uint64]uint64              // element id -> gpui handler id
	inputs     map[uint64]*scene.InputState   // element id -> native text field state
	live       map[uint64]bool                // element ids with a handler in the latest render
}

func (A *App) NewWindow(options WindowOptions, root View) (*Window, error) {
	window := &Window{
		app: A, options: &options, root: root,
		events: map[uint64]func(*client.Event){}, handlers: map[uint64]uint64{}, inputs: map[uint64]*scene.InputState{},
	}

	gpuiWindow, err := A.client.OpenWindow(A.context, client.WindowOptions{
		Title:  options.Title,
		Width:  float32(options.Width),
		Height: float32(options.Height),
		AppID:  A.options.ID,
	}, window.build())
	if err != nil {
		return nil, err
	}

	window.gpuiWindow = gpuiWindow

	return window, nil
}

func (W *Window) Refresh() error {
	return W.gpuiWindow.Set(W.app.context, W.build())
}

func (W *Window) build() *scene.Node {
	W.live = map[uint64]bool{}
	node := W.lower(W.root.Render(), 0, 0)

	for id, handler := range W.handlers {
		if !W.live[id] {
			W.app.client.RemoveHandler(handler)

			delete(W.handlers, id)
			delete(W.events, id)
			delete(W.inputs, id)
		}
	}

	return node
}

func (W *Window) lower(element *Element, parent uint64, index int) *scene.Node {
	id := elementID(parent, index, element.key)
	var node *scene.Node

	if element.input != nil {
		node = W.lowerInput(id, element.input)
	} else if element.text != nil {
		node = scene.Text(id, *element.text)
	} else {
		children := make([]*scene.Node, 0, len(element.children))

		for _, child := range element.children {
			if child != nil {
				children = append(children, W.lower(child, id, len(children)))
			}
		}

		node = scene.Div(id, children...)
	}

	if element.class != "" {
		node = tw.MustCompile(element.class).Apply(node)
	}

	if element.onClick != nil && element.input == nil {
		onClick := element.onClick
		node.OnClick(W.handler(id, func(*client.Event) { onClick() }))
	}

	return node
}

// lowerInput keeps the native field's state per element. A value that differs
// from the last one the field reported is a Go-side edit and resets the field.
func (W *Window) lowerInput(id uint64, input *input) *scene.Node {
	state := W.inputs[id]
	if state == nil {
		state = &scene.InputState{}
		W.inputs[id] = state
	}

	if state.Value != input.value {
		state.Reset(input.value)
	}

	handler := W.handler(id, func(event *client.Event) {
		if state.Accept(event.GetTextChanged()) && input.onChange != nil {
			input.onChange(state.Value)
		}
	})

	return scene.TextInput(id, *state, scene.TextInputOptions{Placeholder: input.placeholder, OnChange: handler})
}

// handler routes the element's gpui events to function from the latest render,
// then re-renders. The gpui handler is registered once per element id.
func (W *Window) handler(id uint64, function func(*client.Event)) uint64 {
	W.events[id] = function
	W.live[id] = true

	if handler, ok := W.handlers[id]; ok {
		return handler
	}

	// gpui's OnClick and OnTextChange register handlers identically.
	handler := W.app.client.OnClick(func(_ context.Context, event *client.Event) error {
		if function := W.events[id]; function != nil {
			function(event)
		}

		return W.Refresh()
	})

	W.handlers[id] = handler

	return handler
}

func elementID(parent uint64, index int, key string) uint64 {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(strconv.FormatUint(parent, 36)))

	if key != "" {
		_, _ = hash.Write([]byte("/k:" + key))
	} else {
		_, _ = hash.Write([]byte("/i:" + strconv.Itoa(index)))
	}

	if id := hash.Sum64(); id != 0 {
		return id
	}

	return 1
}
