package structs

import (
	"fmt"
	"strings"
)

type Field struct {
	Name    string //sid
	Type    string //[]int
	Comment string //comments
	Tag     string //`json="..."`
	Map     bool
	Array   bool
}

func (a *Field) MapType() (k, v string, err error) {
	s := strings.ReplaceAll(a.Type, "map[", "")
	p := strings.Split(s, "]")
	if len(p) != 2 {
		err = fmt.Errorf("len")
		return
	}
	k = p[0]
	v = p[1]
	return
}

func (a *Field) ArrayType() (k string, err error) {
	if !strings.Contains(a.Type, "[]") {
		err = fmt.Errorf("type")
		return
	}
	k = strings.ReplaceAll(a.Type, "[]", "")
	return
}
