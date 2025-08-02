package structs

type Struct struct {
	Package string
	Name    string
	Options map[string]any //first comments
	Imports []string       //fmt...
	Fields  []Field
}
