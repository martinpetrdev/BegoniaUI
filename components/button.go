package components

import begonia "github.com/martinpetrdev/BegoniaUI"

func Button(label string, onClick func()) *begonia.Element {
	return begonia.Div(begonia.Text(label)).
		Class("px-4 py-2 rounded-md bg-zinc-50 text-zinc-900 hover:bg-zinc-200 cursor-pointer").
		OnClick(onClick)
}
