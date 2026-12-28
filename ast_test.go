package apicompat

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestInterfaceWithQualifiedParameter(t *testing.T) {
	const src = `package notifications
type RepoSpec struct{}
type Service interface { MarkRead(repo RepoSpec) error }
type Client interface { Service }`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "service.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Uses: make(map[*ast.Ident]types.Object)}
	conf := types.Config{}
	if _, err := conf.Check("example.org/project/notifications", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	client := file.Decls[2].(*ast.GenDecl).Specs[0].(*ast.TypeSpec).Type.(*ast.InterfaceType)
	if err := resolveInterface(info.Uses, client); err != nil {
		t.Fatal(err)
	}
	if len(client.Methods.List) != 1 || len(client.Methods.List[0].Names) != 1 || client.Methods.List[0].Names[0].Name != "MarkRead" {
		t.Fatalf("unexpected methods: %v", client.Methods.List)
	}
}
