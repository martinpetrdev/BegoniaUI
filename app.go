package begonia

import (
	"context"

	"github.com/moriyoshi/gpui-go/client"
	"github.com/moriyoshi/gpui-go/host"
	"github.com/moriyoshi/gpui-go/scene"
)

type App struct {
	client  *client.Client
	context context.Context
}

func RunApp(appLogic func(app *App) error) error {
	ctx := context.Background()

	err := host.Run(ctx, func(ctx context.Context, client *client.Client) error {
		app := &App{
			client:  client,
			context: ctx,
		}

		err := appLogic(app)
		if err != nil {
			return err
		}

		return app.client.DispatchEvents(app.context)
	})

	return err
}

func (A *App) openGpuiWindow(options client.WindowOptions, node *scene.Node) (*client.Window, error) {
	return A.client.OpenWindow(A.context, options, node)
}
