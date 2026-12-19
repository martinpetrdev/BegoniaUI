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
	input    *input
	children []*Element
}

type input struct {
	value       string
	onChange    func(string)
	placeholder string
}

// Div builds a container. nil children are skipped, so conditional children
// can be passed inline.
func Div(children ...*Element) *Element {
	return &Element{children: children}
}

func Text(s string) *Element {
	return &Element{text: &s}
}

// Input builds a single-line text field showing value. Each edit calls
// onChange, then re-renders the window; the field always shows the value of
// the latest render, so onChange must store the new text for it to stick.
func Input(value string, onChange func(string)) *Element {
	return &Element{input: &input{value: value, onChange: onChange}}
}

// Placeholder sets the hint shown in an empty Input.
func (E *Element) Placeholder(placeholder string) *Element {
	if E.input != nil {
		E.input.placeholder = placeholder
	}

	return E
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
