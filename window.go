package begonia

import (
	"github.com/moriyoshi/gpui-go/client"
	"github.com/moriyoshi/gpui-go/scene"
)

type WindowOptions struct {
	Title  string
	Width  int
	Height int
}

type Window struct {
	app     *App
	options *WindowOptions
}

func (A *App) NewWindow(options WindowOptions) (*Window, error) {
	_, err := A.openGpuiWindow(client.WindowOptions{
		Title:  options.Title,
		Width:  float32(options.Width),
		Height: float32(options.Height),
	}, scene.Div(1))
	if err != nil {
		return nil, err
	}

	return &Window{A, &options}, nil
}
