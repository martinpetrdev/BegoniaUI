package main

import (
	begonia "github.com/martinpetrdev/BegoniaUI"
)

func main() {
	err := begonia.RunApp(func(app *begonia.App) error {
		_, err := app.NewWindow(begonia.WindowOptions{
			Title:  "Begonia test",
			Width:  600,
			Height: 400,
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		panic(err)
	}
}

/*package main

import (
	"context"
	"log"

	"github.com/moriyoshi/gpui-go/client"
	"github.com/moriyoshi/gpui-go/host"
	"github.com/moriyoshi/gpui-go/scene"
	"github.com/moriyoshi/gpui-go/tw"
)

func cls(c string, n *scene.Node) *scene.Node { return tw.MustCompile(c).Apply(n) }

type HelloWorld struct{}

func (hw HelloWorld) Render(ctx context.Context) *scene.Node {
	return scene.Text(11111, "Hello, worldík!")
}

func main() {
	err := host.Run(context.Background(), func(ctx context.Context, app *client.Client) error {
		view := cls("size-full flex flex-col items-center justify-center bg-zinc-950 text-zinc-50 font-[Inter]",
			scene.Div(1,
				cls("w-96 flex flex-col gap-4 p-6 rounded-xl border border-zinc-800 bg-zinc-900 shadow-lg",
					scene.Div(2,
						cls("text-lg font-semibold", HelloWorld{}.Render(ctx)),
						cls("text-sm text-zinc-400", scene.Text(4, "Deploy your new project in one click.")),
						cls("flex flex-row gap-2",
							scene.Div(5,
								cls("px-2 py-0.5 rounded-full text-xs bg-emerald-500/20 text-emerald-400", scene.Div(6, scene.Text(7, "Active"))),
								cls("px-2 py-0.5 rounded-full text-xs border border-zinc-700 text-zinc-300", scene.Div(8, scene.Text(9, "v0.0.5"))),
							)),
						cls("flex flex-row justify-end gap-2",
							scene.Div(10,
								cls("px-4 py-2 rounded-md text-sm border border-zinc-800 hover:bg-zinc-800 cursor-pointer", scene.Div(11, scene.Text(12, "Cancel"))),
								cls("px-4 py-2 rounded-md text-sm font-medium bg-zinc-50 text-zinc-900 hover:bg-zinc-200 cursor-pointer", scene.Div(13, scene.Text(14, "Deploy"))),
							)),
					))))

		_, err := app.OpenWindow(ctx, client.WindowOptions{Title: "tw test", Width: 560, Height: 420}, view)
		if err != nil {
			return err
		}
		return app.DispatchEvents(ctx)
	})
	if err != nil {
		log.Fatal(err)
	}
}
*/
