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
	clicks     map[uint64]func() // element id -> closure from the latest render
	handlers   map[uint64]uint64 // element id -> gpui handler id
	live       map[uint64]bool   // element ids with a click handler in the latest render
}

func (A *App) NewWindow(options WindowOptions, root View) (*Window, error) {
	window := &Window{
		app: A, options: &options, root: root,
		clicks: map[uint64]func(){}, handlers: map[uint64]uint64{},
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
			delete(W.clicks, id)
		}
	}

	return node
}

func (W *Window) lower(element *Element, parent uint64, index int) *scene.Node {
	id := elementID(parent, index, element.key)
	var node *scene.Node

	if element.text != nil {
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

	if element.onClick != nil {
		node.OnClick(W.clickHandler(id, element.onClick))
	}

	return node
}

func (W *Window) clickHandler(id uint64, function func()) uint64 {
	W.clicks[id] = function
	W.live[id] = true

	if handler, ok := W.handlers[id]; ok {
		return handler
	}

	handler := W.app.client.OnClick(func(context.Context, *client.Event) error {
		if function := W.clicks[id]; function != nil {
			function()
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
