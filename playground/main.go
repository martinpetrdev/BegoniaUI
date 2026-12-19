package main

import (
	"strconv"

	begonia "github.com/martinpetrdev/BegoniaUI"
	"github.com/martinpetrdev/BegoniaUI/components"
)

type Counter struct {
	count int
}

func (c *Counter) Render() *begonia.Element {
	return begonia.Div(
		begonia.Text("Count: "+strconv.Itoa(c.count)),
		components.Button("Increment", func() { c.count++ }),
	).Class("size-full flex flex-col items-center justify-center gap-4 bg-zinc-950 text-zinc-50")
}

func main() {
	err := begonia.RunApp(begonia.AppOptions{ID: "dev.begonia.Playground"}, func(app *begonia.App) error {
		_, err := app.NewWindow(begonia.WindowOptions{
			Title:  "Begonia test",
			Width:  600,
			Height: 400,
		}, &Counter{})

		return err
	})
	if err != nil {
		panic(err)
	}
}
