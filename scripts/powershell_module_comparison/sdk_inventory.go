// sdk_inventory statically follows package-local request builders. It executes
// no SDK code, acquires no credentials, and reports unresolved remote methods.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type value struct {
	text    string
	path    []string
	keys    []string
	request *operation
}
type operation struct {
	Service           string   `json:"service"`
	Method            string   `json:"method"`
	Route             string   `json:"route"`
	Source            string   `json:"source"`
	Line              int      `json:"line"`
	QueryKeys         []string `json:"query_keys"`
	PayloadExpression string   `json:"payload_expression,omitempty"`
}
type function struct {
	declaration *ast.FuncDecl
	source      string
}
type inventory struct {
	Operations   []operation `json:"operations"`
	Unresolved   []string    `json:"unresolved"`
	SourceSHA256 string      `json:"source_sha256"`
}
type evaluator struct {
	fset       *token.FileSet
	constants  map[string]ast.Expr
	functions  map[string][]function
	service    string
	operations []operation
	active     map[*ast.FuncDecl]bool
}

func clone(env map[string]value) map[string]value {
	copy := make(map[string]value, len(env))
	for k, v := range env {
		copy[k] = v
	}
	return copy
}
func name(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.IndexExpr:
		return name(x.X)
	case *ast.IndexListExpr:
		return name(x.X)
	}
	return ""
}
func unknown(label string) value { return value{text: "{" + label + "}"} }
func (e *evaluator) eval(expr ast.Expr, env map[string]value, depth int) value {
	if expr == nil || depth > 16 {
		return unknown("unresolved")
	}
	switch x := expr.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			text, err := strconv.Unquote(x.Value)
			if err == nil {
				return value{text: text}
			}
		}
	case *ast.Ident:
		if v, ok := env[x.Name]; ok {
			return v
		}
		if x.Name == "nil" {
			return value{}
		}
		if c, ok := e.constants[x.Name]; ok {
			return e.eval(c, env, depth+1)
		}
		return unknown(x.Name)
	case *ast.SelectorExpr:
		if prefix, ok := x.X.(*ast.Ident); ok && prefix.Name == "http" && strings.HasPrefix(x.Sel.Name, "Method") {
			return value{text: strings.ToUpper(strings.TrimPrefix(x.Sel.Name, "Method"))}
		}
		return unknown(x.Sel.Name)
	case *ast.UnaryExpr:
		return e.eval(x.X, env, depth+1)
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			return value{text: e.eval(x.X, env, depth+1).text + e.eval(x.Y, env, depth+1).text}
		}
	case *ast.CompositeLit:
		if name(x.Type) == "Request" {
			fields := map[string]ast.Expr{}
			for _, item := range x.Elts {
				if kv, ok := item.(*ast.KeyValueExpr); ok {
					fields[name(kv.Key)] = kv.Value
				}
			}
			method := e.eval(fields["Method"], env, depth+1).text
			path := e.eval(fields["Path"], env, depth+1).path
			route := "/" + strings.Join(path, "/")
			if urlExpr := fields["URL"]; urlExpr != nil {
				route = e.eval(urlExpr, env, depth+1).text
			}
			position := e.fset.Position(x.Pos())
			query := e.eval(fields["Query"], env, depth+1)
			op := operation{Service: e.service, Method: method, Route: route, Source: filepath.ToSlash(position.Filename), Line: position.Line, QueryKeys: query.keys}
			if body := fields["Body"]; body != nil {
				op.PayloadExpression = name(body)
			}
			if strings.HasPrefix(route, "/") && route != "/" && !strings.Contains(method, "{") && method != "" {
				e.operations = append(e.operations, op)
			}
			return value{request: &op}
		}
		v := value{}
		for _, item := range x.Elts {
			if kv, ok := item.(*ast.KeyValueExpr); ok {
				v.keys = append(v.keys, e.eval(kv.Key, env, depth+1).text)
			} else {
				v.path = append(v.path, e.eval(item, env, depth+1).text)
			}
		}
		return v
	case *ast.CallExpr:
		called := name(x.Fun)
		args := make([]value, len(x.Args))
		for i, arg := range x.Args {
			args[i] = e.eval(arg, env, depth+1)
		}
		if called == "append" && len(args) > 0 {
			v := args[0]
			for i, arg := range args[1:] {
				if x.Ellipsis.IsValid() && i == len(args)-2 {
					v.path = append(v.path, arg.path...)
				} else {
					v.path = append(v.path, arg.text)
				}
			}
			return v
		}
		if called == "Set" && len(args) > 0 {
			if selector, ok := x.Fun.(*ast.SelectorExpr); ok {
				if id, ok := selector.X.(*ast.Ident); ok {
					v := env[id.Name]
					v.keys = append(v.keys, args[0].text)
					env[id.Name] = v
				}
			}
		}
		if called == "make" {
			return value{}
		}
		if called == "TrimSpace" && len(args) > 0 {
			return args[0]
		}
		if x.Ellipsis.IsValid() && len(args) > 0 {
			last := args[len(args)-1]
			args = args[:len(args)-1]
			for _, part := range last.path {
				args = append(args, value{text: part})
			}
		}
		for _, fn := range e.functions[called] {
			if e.active[fn.declaration] {
				continue
			}
			return e.call(fn, args, depth+1)
		}
	}
	return unknown(name(expr))
}

func (e *evaluator) condition(expr ast.Expr, env map[string]value) (bool, bool) {
	binary, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return false, false
	}
	left, right := e.eval(binary.X, env, 1), e.eval(binary.Y, env, 1)
	// Symbolic path arguments represent a supplied nonempty segment. This
	// distinguishes collection calls (literal empty identity) from item calls.
	if literal, ok := binary.Y.(*ast.BasicLit); ok && literal.Kind == token.STRING && right.text == "" && strings.HasPrefix(left.text, "{") {
		if binary.Op == token.NEQ {
			return true, true
		}
		if binary.Op == token.EQL {
			return false, true
		}
	}
	if strings.Contains(left.text+right.text, "{") {
		return false, false
	}
	switch binary.Op {
	case token.EQL:
		return left.text == right.text, true
	case token.NEQ:
		return left.text != right.text, true
	}
	return false, false
}

func (e *evaluator) statements(statements []ast.Stmt, env map[string]value, depth int) (value, bool) {
	for _, statement := range statements {
		switch x := statement.(type) {
		case *ast.AssignStmt:
			for i, rhs := range x.Rhs {
				v := e.eval(rhs, env, depth)
				if i < len(x.Lhs) {
					if id, ok := x.Lhs[i].(*ast.Ident); ok {
						env[id.Name] = v
					}
				}
			}
		case *ast.DeclStmt:
			if declaration, ok := x.Decl.(*ast.GenDecl); ok {
				for _, spec := range declaration.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok {
						for i, id := range v.Names {
							if i < len(v.Values) {
								env[id.Name] = e.eval(v.Values[i], env, depth)
							}
						}
					}
				}
			}
		case *ast.ExprStmt:
			e.eval(x.X, env, depth)
		case *ast.ReturnStmt:
			if len(x.Results) > 0 {
				return e.eval(x.Results[0], env, depth), true
			}
		case *ast.IfStmt:
			if x.Init != nil {
				e.statements([]ast.Stmt{x.Init}, env, depth)
			}
			if yes, known := e.condition(x.Cond, env); known {
				if yes {
					if v, returned := e.statements(x.Body.List, env, depth); returned {
						return v, true
					}
				} else if x.Else != nil {
					if block, ok := x.Else.(*ast.BlockStmt); ok {
						if v, returned := e.statements(block.List, env, depth); returned {
							return v, true
						}
					}
				}
			} else {
				// Inspect both branches for evidence, but do not let validation
				// returns prevent discovery of the following operation.
				e.statements(x.Body.List, clone(env), depth)
				if block, ok := x.Else.(*ast.BlockStmt); ok {
					e.statements(block.List, clone(env), depth)
				}
			}
		case *ast.BlockStmt:
			e.statements(x.List, clone(env), depth)
		case *ast.RangeStmt:
			branch := clone(env)
			if id, ok := x.Key.(*ast.Ident); ok {
				branch[id.Name] = unknown(id.Name)
			}
			if id, ok := x.Value.(*ast.Ident); ok {
				branch[id.Name] = unknown(id.Name)
			}
			e.statements(x.Body.List, branch, depth)
		}
	}
	return value{}, false
}

func (e *evaluator) call(fn function, args []value, depth int) value {
	if depth > 16 || e.active[fn.declaration] || fn.declaration.Body == nil {
		return unknown("dynamic")
	}
	e.active[fn.declaration] = true
	defer delete(e.active, fn.declaration)
	env := map[string]value{}
	index := 0
	for _, field := range fn.declaration.Type.Params.List {
		for _, id := range field.Names {
			if _, variadic := field.Type.(*ast.Ellipsis); variadic {
				v := value{}
				for _, arg := range args[index:] {
					v.path = append(v.path, arg.text)
				}
				env[id.Name] = v
				index = len(args)
			} else if index < len(args) {
				env[id.Name] = args[index]
				index++
			} else {
				env[id.Name] = unknown(id.Name)
			}
		}
	}
	v, _ := e.statements(fn.declaration.Body.List, env, depth)
	return v
}

func collect(root string) (inventory, error) {
	result := inventory{Operations: []operation{}, Unresolved: []string{}}
	files, err := os.OpenRoot(root)
	if err != nil {
		return result, err
	}
	defer func() { _ = files.Close() }()
	hash := sha256.New()
	packages := map[string][]string{}
	contents := map[string][]byte{}
	err = filepath.WalkDir(filepath.Join(root, "msteams"), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			relative, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			data, err := files.ReadFile(relative)
			if err != nil {
				return err
			}
			contents[path] = data
			hash.Write([]byte(filepath.ToSlash(relative)))
			hash.Write(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
			packages[filepath.Dir(path)] = append(packages[filepath.Dir(path)], path)
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	result.SourceSHA256 = hex.EncodeToString(hash.Sum(nil))
	directories := make([]string, 0, len(packages))
	for directory := range packages {
		directories = append(directories, directory)
	}
	sort.Strings(directories)
	for _, directory := range directories {
		if strings.Contains(filepath.ToSlash(directory), "/internal/") {
			continue
		}
		e := evaluator{fset: token.NewFileSet(), constants: map[string]ast.Expr{}, functions: map[string][]function{}, service: filepath.Base(directory), active: map[*ast.FuncDecl]bool{}}
		for _, path := range packages[directory] {
			relative, _ := filepath.Rel(root, path)
			file, err := parser.ParseFile(e.fset, filepath.ToSlash(relative), contents[path], 0)
			if err != nil {
				return result, err
			}
			for _, declaration := range file.Decls {
				switch x := declaration.(type) {
				case *ast.GenDecl:
					if x.Tok == token.CONST {
						for _, spec := range x.Specs {
							if v, ok := spec.(*ast.ValueSpec); ok {
								for i, id := range v.Names {
									if i < len(v.Values) {
										e.constants[id.Name] = v.Values[i]
									}
								}
							}
						}
					}
				case *ast.FuncDecl:
					e.functions[x.Name.Name] = append(e.functions[x.Name.Name], function{x, relative})
				}
			}
		}
		names := make([]string, 0, len(e.functions))
		for n := range e.functions {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			for _, fn := range e.functions[n] {
				f := fn.declaration
				if f.Recv == nil || !f.Name.IsExported() || len(f.Type.Params.List) == 0 {
					continue
				}
				first, ok := f.Type.Params.List[0].Type.(*ast.SelectorExpr)
				if !ok || first.Sel.Name != "Context" {
					continue
				}
				before := len(e.operations)
				e.call(fn, nil, 0)
				if len(e.operations) == before {
					result.Unresolved = append(result.Unresolved, filepath.ToSlash(fn.source)+":"+f.Name.Name)
				}
			}
		}
		result.Operations = append(result.Operations, e.operations...)
	}
	unique := map[string]operation{}
	for _, op := range result.Operations {
		keys := map[string]bool{}
		for _, key := range op.QueryKeys {
			if key != "" && !strings.Contains(key, "{") {
				keys[key] = true
			}
		}
		op.QueryKeys = []string{}
		for key := range keys {
			op.QueryKeys = append(op.QueryKeys, key)
		}
		sort.Strings(op.QueryKeys)
		key := op.Service + "|" + op.Method + "|" + op.Route + "|" + op.Source + fmt.Sprint(op.Line)
		unique[key] = op
	}
	result.Operations = []operation{}
	for _, op := range unique {
		result.Operations = append(result.Operations, op)
	}
	sort.Slice(result.Operations, func(i, j int) bool {
		a, b := result.Operations[i], result.Operations[j]
		return a.Service+a.Route+a.Method+a.Source+fmt.Sprint(a.Line) < b.Service+b.Route+b.Method+b.Source+fmt.Sprint(b.Line)
	})
	sort.Strings(result.Unresolved)
	return result, nil
}
func main() {
	root := flag.String("root", ".", "SDK repository root")
	flag.Parse()
	result, err := collect(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
