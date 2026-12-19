package main

import (
	_ "embed"

	begonia "github.com/martinpetrdev/BegoniaUI"
	_ "github.com/martinpetrdev/BegoniaUI/components" // registers <Button>
)

//go:embed index.xml
var markup string

type Greeter struct {
	Name     string
	Greeting string
}

func (G *Greeter) Submit() {
	G.Greeting = "Hola " + G.Name
	G.Name = ""
}

func main() {
	view, err := begonia.Markup(markup, &Greeter{})
	if err != nil {
		panic(err)
	}

	err = begonia.RunApp(begonia.AppOptions{ID: "dev.begonia.Playground"}, func(app *begonia.App) error {
		_, err := app.NewWindow(begonia.WindowOptions{
			Title:  "Begonia test",
			Width:  600,
			Height: 400,
		}, view)

		return err
	})
	if err != nil {
		panic(err)
	}
}
