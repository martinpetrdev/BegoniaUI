package begonia

// View is a stateful root, like GPUI's Render. Stateless components are plain
// functions returning *Element.
type View interface {
	Render() *Element
}

type Element struct {
	text     *string
	class    string
	key      string
	onClick  func()
	children []*Element
}

// Div builds a container. nil children are skipped, so conditional children
// can be passed inline.
func Div(children ...*Element) *Element {
	return &Element{children: children}
}

func Text(s string) *Element {
	return &Element{text: &s}
}

// Class appends Tailwind classes.
func (E *Element) Class(classes string) *Element {
	if E.class != "" {
		E.class += " "
	}

	E.class += classes

	return E
}

// Key keeps the element's identity (hover, focus, input state) when siblings
// are reordered. Without it identity is the element's position.
func (E *Element) Key(key string) *Element {
	E.key = key
	return E
}

// OnClick runs function, then re-renders the window.
func (E *Element) OnClick(function func()) *Element {
	E.onClick = function

	return E
}

func (E *Element) Child(children ...*Element) *Element {
	E.children = append(E.children, children...)

	return E
}
