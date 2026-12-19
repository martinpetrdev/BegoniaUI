package components

import begonia "github.com/martinpetrdev/BegoniaUI"

const buttonClass = "px-4 py-2 rounded-md bg-zinc-50 text-zinc-900 hover:bg-zinc-200 cursor-pointer"

func init() {
	begonia.Tags["Button"] = func(children ...*begonia.Element) *begonia.Element {
		return begonia.Div(children...).Class(buttonClass)
	}
}

func Button(label string, onClick func()) *begonia.Element {
	return begonia.Div(begonia.Text(label)).Class(buttonClass).OnClick(onClick)
}
