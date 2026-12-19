package begonia

import (
	"context"

	"github.com/moriyoshi/gpui-go/client"
	"github.com/moriyoshi/gpui-go/host"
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
