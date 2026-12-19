package begonia

import (
	"encoding/xml"
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

// Tags maps markup tag names to element constructors. Attributes
// className, key and onClick are applied to whatever they
// return. <Text> and <Input> are built in.
var Tags = map[string]func(children ...*Element) *Element{
	"Div": Div,
}

var (
	binding     = regexp.MustCompile(`\{(\w+)\}`)
	soleBinding = regexp.MustCompile(`^\{(\w+)\}$`)
)

type markupNode struct {
	tag      string
	attrs    []xml.Attr
	text     string
	children []*markupNode
}

type markupView struct {
	root  *markupNode
	model reflect.Value
}

// Markup parses XML markup into a View bound to model, a pointer to a struct.
//
//	<Div className="flex gap-2">
//	    <Text>Count: {count}</Text>
//	    <Button onClick="Increment">Increment</Button>
//	    <Input value="{name}" placeholder="Your name" />
//	</Div>
//
// {name} reads a field or calls a func() T method on model, onClick calls a
// func() method. Input's value binds both ways to a string field. The first letter is matched case-insensitively, so {count}
// finds Count. Tags, bindings and handlers are checked here, not at render.
func Markup(source string, model any) (View, error) {
	value := reflect.ValueOf(model)
	if value.Kind() != reflect.Pointer || value.Elem().Kind() != reflect.Struct {
		return nil, fmt.Errorf("markup: model must be a pointer to a struct, got %T", model)
	}

	view := &markupView{model: value}
	decoder := xml.NewDecoder(strings.NewReader(source))

	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("markup: no root element: %w", err)
		}

		if start, ok := token.(xml.StartElement); ok {
			view.root, err = view.parse(decoder, start)
			if err != nil {
				return nil, err
			}

			return view, nil
		}
	}
}

func (V *markupView) parse(decoder *xml.Decoder, start xml.StartElement) (*markupNode, error) {
	line, _ := decoder.InputPos()
	node := &markupNode{tag: start.Name.Local, attrs: start.Attr}
	fail := func(format string, args ...any) error {
		return fmt.Errorf("markup line %d: <%s> %s", line, node.tag, fmt.Sprintf(format, args...))
	}

	if _, ok := Tags[node.tag]; !ok && node.tag != "Text" && node.tag != "Input" {
		return nil, fail("unknown tag")
	}

	if node.tag == "Input" {
		match := soleBinding.FindStringSubmatch(node.attr("value"))
		if match == nil {
			return nil, fail(`needs value="{Field}"`)
		}

		if field := V.lookup(match[1]); field.Kind() != reflect.String || !field.CanSet() {
			return nil, fail("value: %s has no exported string field %s", V.model.Type(), match[1])
		}
	}

	for _, attr := range node.attrs {
		switch attr.Name.Local {
		case "value", "placeholder":
			if node.tag != "Input" {
				return nil, fail("unknown attribute %q", attr.Name.Local)
			}

			if err := V.checkBindings(attr.Value); err != nil {
				return nil, fail("%s: %v", attr.Name.Local, err)
			}
		case "onClick":
			if method := V.lookup(attr.Value); method.Kind() != reflect.Func || method.Type().NumIn() != 0 || method.Type().NumOut() != 0 {
				return nil, fail("onClick: %s has no method %s()", V.model.Type(), attr.Value)
			}
		case "className", "key":
			if err := V.checkBindings(attr.Value); err != nil {
				return nil, fail("%s: %v", attr.Name.Local, err)
			}
		default:
			return nil, fail("unknown attribute %q", attr.Name.Local)
		}
	}

	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, fail("%v", err)
		}

		switch token := token.(type) {
		case xml.StartElement:
			if node.tag == "Text" || node.tag == "Input" {
				return nil, fail("cannot contain elements")
			}

			child, err := V.parse(decoder, token)
			if err != nil {
				return nil, err
			}

			node.children = append(node.children, child)
		case xml.CharData:
			text := strings.TrimSpace(string(token))
			if text == "" {
				continue
			}

			if node.tag == "Input" {
				return nil, fail("cannot contain text")
			}

			if err := V.checkBindings(text); err != nil {
				return nil, fail("%v", err)
			}

			// Bare text in any other tag becomes a <Text> child.
			if node.tag == "Text" {
				node.text += text
			} else {
				node.children = append(node.children, &markupNode{tag: "Text", text: text})
			}
		case xml.EndElement:
			return node, nil
		}
	}
}

func (V *markupView) Render() *Element {
	return V.build(V.root)
}

func (V *markupView) build(node *markupNode) *Element {
	var element *Element

	switch node.tag {
	case "Text":
		element = Text(V.interpolate(node.text))
	case "Input":
		field := V.lookup(soleBinding.FindStringSubmatch(node.attr("value"))[1])
		element = Input(field.String(), field.SetString)
	default:
		children := make([]*Element, len(node.children))
		for i, child := range node.children {
			children[i] = V.build(child)
		}

		element = Tags[node.tag](children...)
	}

	for _, attr := range node.attrs {
		switch attr.Name.Local {
		case "className":
			element.Class(V.interpolate(attr.Value))
		case "key":
			element.Key(V.interpolate(attr.Value))
		case "placeholder":
			element.Placeholder(V.interpolate(attr.Value))
		case "onClick":
			method := V.lookup(attr.Value)
			element.OnClick(func() { method.Call(nil) })
		}
	}

	return element
}

// lookup finds a method or exported field by name, first letter either case.
func (V *markupView) lookup(name string) reflect.Value {
	for _, candidate := range []string{name, strings.ToUpper(name[:1]) + name[1:]} {
		if method := V.model.MethodByName(candidate); method.IsValid() {
			return method
		}

		if field := V.model.Elem().FieldByName(candidate); field.IsValid() && field.CanInterface() {
			return field
		}
	}

	return reflect.Value{}
}

func (V *markupView) checkBindings(text string) error {
	for _, match := range binding.FindAllStringSubmatch(text, -1) {
		value := V.lookup(match[1])
		if !value.IsValid() {
			return fmt.Errorf("{%s}: %s has no exported field or method %s", match[1], V.model.Type(), match[1])
		}

		if value.Kind() == reflect.Func && (value.Type().NumIn() != 0 || value.Type().NumOut() != 1) {
			return fmt.Errorf("{%s}: method must be func() T", match[1])
		}
	}

	return nil
}

func (V *markupView) interpolate(text string) string {
	return binding.ReplaceAllStringFunc(text, func(match string) string {
		value := V.lookup(match[1 : len(match)-1])
		if value.Kind() == reflect.Func {
			value = value.Call(nil)[0]
		}

		return fmt.Sprint(value.Interface())
	})
}

func (N *markupNode) attr(name string) string {
	for _, attr := range N.attrs {
		if attr.Name.Local == name {
			return attr.Value
		}
	}

	return ""
}
