package begonia

import (
	"context"

	"github.com/moriyoshi/gpui-go/client"
	"github.com/moriyoshi/gpui-go/host"
)

type AppOptions struct {
	// ID is the Wayland app_id / X11 WM_CLASS, e.g. "dev.example.MyApp".
	// It should match the .desktop file name.
	ID string
}

type App struct {
	options AppOptions
	client  *client.Client
	context context.Context
}

func RunApp(options AppOptions, appLogic func(app *App) error) error {
	ctx := context.Background()

	err := host.Run(ctx, func(ctx context.Context, client *client.Client) error {
		app := &App{
			options: options,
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
