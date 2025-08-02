package structs

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
)

func Parse(filename string) (res Struct) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		fmt.Println(err)
		return
	}

	// package
	res.Package = node.Name.String()

	// options
	if len(node.Comments) > 0 {
		res.Options = parseOptions(node.Comments[0].Text())
	}

	// imports
	for _, x := range node.Imports {
		if x.Path != nil {
			p := x.Path.Value
			p = strings.ReplaceAll(p, `"`, "")
			res.Imports = append(res.Imports, p)
		}
	}

	// struct name
	for _, node := range node.Decls {
		switch node.(type) {
		case *ast.GenDecl:
			genDecl := node.(*ast.GenDecl)
			for _, spec := range genDecl.Specs {
				switch spec.(type) {
				case *ast.TypeSpec:
					typeSpec := spec.(*ast.TypeSpec)
					res.Name = typeSpec.Name.Name
				}
			}
		}
	}

	// fields
	ast.Inspect(node, func(n ast.Node) bool {
		fn, ok := n.(*ast.StructType)
		if !ok {
			return true
		}

		for _, x := range fn.Fields.List {
			var field Field
			if x == nil {
				continue
			}
			if len(x.Names) > 0 {
				field.Name = strings.TrimSpace(x.Names[0].Name)
			}

			field.Type = types.ExprString(x.Type)
			field.Type = strings.ReplaceAll(field.Type, "interface{}", "any")
			field.Map = strings.Contains(field.Type, "map[")
			field.Array = strings.Contains(field.Type, "[]")

			if x.Comment != nil {
				field.Comment = strings.TrimSpace(x.Comment.Text())
				field.Comment = strings.ReplaceAll(field.Comment, "//", "")
			}

			if x.Tag != nil {
				field.Tag = strings.TrimSpace(x.Tag.Value)
			}

			res.Fields = append(res.Fields, field)
		}

		return true
	})

	return
}
