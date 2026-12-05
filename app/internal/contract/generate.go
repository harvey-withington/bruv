package contract

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/packages"
)

// Generate returns the TypeScript contract for spec, loading its packages
// from the module at dir.
func Generate(dir string, spec Spec) ([]byte, error) {
	var paths []string
	for _, s := range spec.Scopes {
		paths = append(paths, s.Package)
	}
	for _, e := range spec.Extra {
		paths = append(paths, e.Package)
	}
	for _, e := range spec.Events {
		for _, source := range e.Sources {
			paths = append(paths, source.Package)
		}
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)

	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedImports,
		Dir:  dir,
	}
	pkgs, err := packages.Load(cfg, paths...)
	if err != nil {
		return nil, err
	}
	byPath := map[string]*packages.Package{}
	for _, p := range pkgs {
		if len(p.Errors) > 0 {
			return nil, fmt.Errorf("loading %s: %v", p.PkgPath, p.Errors[0])
		}
		byPath[p.PkgPath] = p
	}

	g := &generator{decls: map[string]string{}, owners: map[string]string{}}
	for _, e := range spec.Extra {
		named, err := lookup(byPath, e.Package, e.Type)
		if err != nil {
			return nil, err
		}
		if _, err := g.tsType(named); err != nil {
			return nil, err
		}
	}
	var scopes []scopeOut
	for _, s := range spec.Scopes {
		named, err := lookup(byPath, s.Package, s.Type)
		if err != nil {
			return nil, err
		}
		out, err := g.scope(s, named, methodDocs(byPath[s.Package], s.Type))
		if err != nil {
			return nil, err
		}
		scopes = append(scopes, out)
	}
	var feeds []feedOut
	for _, e := range spec.Events {
		out, err := g.feed(e, byPath)
		if err != nil {
			return nil, err
		}
		feeds = append(feeds, out)
	}
	return g.render(scopes, feeds), nil
}

// topicPrefix starts the name of a topic constant unless its source says
// otherwise: TopicCardUpdated is the topic whose payload is the type
// CardUpdated.
const topicPrefix = "Topic"

type feedOut struct {
	name   string
	topics []topicOut
}

type topicOut struct {
	topic   string
	payload string
}

// feed pairs each topic constant of the feed's sources with the type
// named after it.
func (g *generator) feed(e Feed, pkgs map[string]*packages.Package) (feedOut, error) {
	out := feedOut{name: e.Name}
	for _, source := range e.Sources {
		p := pkgs[source.Package]
		if p == nil {
			return out, fmt.Errorf("package %s not loaded", source.Package)
		}
		prefix := cmp.Or(source.Prefix, topicPrefix)
		scope := p.Types.Scope()
		for _, n := range scope.Names() {
			c, ok := scope.Lookup(n).(*types.Const)
			if !ok || !strings.HasPrefix(n, prefix) || c.Val().Kind() != constant.String {
				continue
			}
			typeName := strings.TrimPrefix(n, prefix)
			named, err := lookup(pkgs, source.Package, typeName)
			if err != nil {
				return out, fmt.Errorf("%s needs a payload type named %s: %w", n, typeName, err)
			}
			payload, err := g.tsType(named)
			if err != nil {
				return out, err
			}
			out.topics = append(out.topics, topicOut{topic: constant.StringVal(c.Val()), payload: payload})
		}
	}
	sort.Slice(out.topics, func(i, j int) bool { return out.topics[i].topic < out.topics[j].topic })
	return out, nil
}

func lookup(pkgs map[string]*packages.Package, path, name string) (*types.Named, error) {
	p, ok := pkgs[path]
	if !ok {
		return nil, fmt.Errorf("package %s wasn't loaded", path)
	}
	obj := p.Types.Scope().Lookup(name)
	if obj == nil {
		return nil, fmt.Errorf("%s has no type %s", path, name)
	}
	named, ok := obj.Type().(*types.Named)
	if !ok {
		return nil, fmt.Errorf("%s.%s isn't a named type", path, name)
	}
	return named, nil
}

// methodDocs are the doc comments of typeName's methods, by method name.
func methodDocs(p *packages.Package, typeName string) map[string]string {
	docs := map[string]string{}
	for _, file := range p.Syntax {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 || fn.Doc == nil {
				continue
			}
			recv := fn.Recv.List[0].Type
			if star, ok := recv.(*ast.StarExpr); ok {
				recv = star.X
			}
			if id, ok := recv.(*ast.Ident); ok && id.Name == typeName {
				docs[fn.Name.Name] = strings.TrimSpace(fn.Doc.Text())
			}
		}
	}
	return docs
}

type generator struct {
	decls  map[string]string // TypeScript name -> its declaration
	owners map[string]string // TypeScript name -> the Go type it came from
}

type scopeOut struct {
	name    string
	methods []methodOut
}

type methodOut struct {
	wire, doc, signature string
}

func (g *generator) scope(s Scope, named *types.Named, docs map[string]string) (scopeOut, error) {
	out := scopeOut{name: s.Name}
	set := types.NewMethodSet(types.NewPointer(named))
	for i := range set.Len() {
		fn := set.At(i).Obj().(*types.Func)
		if !fn.Exported() {
			continue
		}
		where := s.Type + "." + fn.Name()
		if !slices.ContainsFunc(Verbs, func(v string) bool { return startsWithWord(fn.Name(), v) }) {
			return out, fmt.Errorf("%s: a method name starts with one of %s", where, strings.Join(Verbs, ", "))
		}
		sig := fn.Type().(*types.Signature)
		if sig.Variadic() {
			return out, fmt.Errorf("%s: variadic parameters can't cross the API", where)
		}
		var params []string
		for j := range sig.Params().Len() {
			p := sig.Params().At(j)
			if j == 0 && isNamed(p.Type(), "context", "Context") {
				continue
			}
			ts, err := g.tsType(p.Type())
			if err != nil {
				return out, fmt.Errorf("%s: %w", where, err)
			}
			name := p.Name()
			if name == "" || name == "_" {
				name = "arg" + strconv.Itoa(len(params)+1)
			}
			params = append(params, name+": "+ts)
		}
		results := sig.Results().Len()
		if results > 0 && isError(sig.Results().At(results-1).Type()) {
			results--
		}
		result := "void"
		switch results {
		case 0:
		case 1:
			// A method that returns a pointer returns it or an error,
			// never neither: the pointer is how Go avoids a copy, not a
			// "may be absent". (A field that may be absent stays a
			// pointer, and stays nullable.)
			returned := sig.Results().At(0).Type()
			if ptr, ok := types.Unalias(returned).(*types.Pointer); ok && results < sig.Results().Len() {
				returned = ptr.Elem()
			}
			ts, err := g.tsType(returned)
			if err != nil {
				return out, fmt.Errorf("%s: %w", where, err)
			}
			result = ts
		default:
			return out, fmt.Errorf("%s: return one value (and an error); wrap several in a struct", where)
		}
		out.methods = append(out.methods, methodOut{
			wire:      fn.Name(),
			doc:       docs[fn.Name()],
			signature: fmt.Sprintf("%s(%s): Promise<%s>", lowerFirst(fn.Name()), strings.Join(params, ", "), result),
		})
	}
	sort.Slice(out.methods, func(i, j int) bool { return out.methods[i].wire < out.methods[j].wire })
	return out, nil
}

// tsType is the TypeScript for a Go type as encoding/json writes it,
// declaring any named struct or enum it meets on the way.
func (g *generator) tsType(t types.Type) (string, error) {
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		switch {
		case t.Info()&types.IsString != 0:
			return "string", nil
		case t.Info()&types.IsBoolean != 0:
			return "boolean", nil
		case t.Info()&types.IsNumeric != 0:
			return "number", nil
		}
	case *types.Named:
		switch {
		case isNamed(t, "time", "Time"):
			return "string", nil
		case isNamed(t, "encoding/json", "RawMessage"):
			return "unknown", nil
		case t.Obj().Pkg() == nil:
			return "", fmt.Errorf("%s can't cross the API", t)
		}
		switch t.Underlying().(type) {
		case *types.Struct, *types.Basic:
			return g.declare(t)
		}
		return g.tsType(t.Underlying())
	case *types.Pointer:
		inner, err := g.tsType(t.Elem())
		return inner + " | null", err
	case *types.Slice:
		if b, ok := t.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Byte {
			return "string", nil // encoding/json writes []byte as base64
		}
		return g.list(t.Elem())
	case *types.Array:
		return g.list(t.Elem())
	case *types.Map:
		if b, ok := t.Key().Underlying().(*types.Basic); !ok || b.Info()&types.IsString == 0 {
			return "", fmt.Errorf("a map crossing the API needs string keys, not %s", t.Key())
		}
		value, err := g.tsType(t.Elem())
		return "Record<string, " + value + ">", err
	case *types.Interface:
		if t.Empty() {
			return "unknown", nil
		}
	}
	return "", fmt.Errorf("%s can't cross the API", t)
}

func (g *generator) list(elem types.Type) (string, error) {
	inner, err := g.tsType(elem)
	if strings.Contains(inner, " | ") {
		inner = "(" + inner + ")"
	}
	return inner + "[]", err
}

// declare records named's TypeScript declaration and returns its name.
func (g *generator) declare(named *types.Named) (string, error) {
	name := named.Obj().Name()
	owner := named.Obj().Pkg().Path() + "." + name
	if prev, ok := g.owners[name]; ok {
		if prev != owner {
			return "", fmt.Errorf("two types named %s cross the API: %s and %s", name, prev, owner)
		}
		return name, nil
	}
	g.owners[name] = owner // before recursing: a type may hold itself

	if _, ok := named.Underlying().(*types.Basic); ok {
		decl, err := g.enum(named)
		g.decls[name] = decl
		return name, err
	}

	st := named.Underlying().(*types.Struct)
	var extends, fields []string
	for i := range st.NumFields() {
		f := st.Field(i)
		if !f.Exported() {
			continue
		}
		tag := reflect.StructTag(st.Tag(i)).Get("json")
		jsonName, opts, _ := strings.Cut(tag, ",")
		if jsonName == "-" {
			continue
		}
		if f.Embedded() && jsonName == "" {
			base, err := g.tsType(f.Type())
			if err != nil {
				return "", fmt.Errorf("%s.%s: %w", name, f.Name(), err)
			}
			extends = append(extends, base)
			continue
		}
		if jsonName == "" {
			return "", fmt.Errorf("%s.%s needs a json tag: the name is part of the contract", name, f.Name())
		}
		ts, err := g.tsType(f.Type())
		if err != nil {
			return "", fmt.Errorf("%s.%s: %w", name, f.Name(), err)
		}
		optional := ""
		if slices.Contains(strings.Split(opts, ","), "omitempty") {
			optional = "?"
		}
		fields = append(fields, fmt.Sprintf("  %s%s: %s\n", jsonName, optional, ts))
	}
	head := "export interface " + name
	if len(extends) > 0 {
		head += " extends " + strings.Join(extends, ", ")
	}
	g.decls[name] = head + " {\n" + strings.Join(fields, "") + "}\n"
	return name, nil
}

// enum declares a named basic type: the union of its package's constants
// when it has any, the basic type otherwise.
func (g *generator) enum(named *types.Named) (string, error) {
	base, err := g.tsType(named.Underlying())
	if err != nil {
		return "", err
	}
	var values []string
	scope := named.Obj().Pkg().Scope()
	for _, n := range scope.Names() {
		c, ok := scope.Lookup(n).(*types.Const)
		if !ok || !types.Identical(c.Type(), named) {
			continue
		}
		if c.Val().Kind() == constant.String {
			values = append(values, "'"+constant.StringVal(c.Val())+"'")
		} else {
			values = append(values, c.Val().ExactString())
		}
	}
	if len(values) > 0 {
		slices.Sort(values)
		base = strings.Join(values, " | ")
	}
	return "export type " + named.Obj().Name() + " = " + base + "\n", nil
}

func (g *generator) render(scopes []scopeOut, feeds []feedOut) []byte {
	var b bytes.Buffer
	b.WriteString("// Code generated by `npm run generate` (app/cmd/gencontract) from the Go API; DO NOT EDIT.\n")
	b.WriteString("// The types, the methods of each scope, and their wire names.\n")

	names := make([]string, 0, len(g.decls))
	for n := range g.decls {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		b.WriteString("\n" + g.decls[n])
	}
	for _, s := range scopes {
		fmt.Fprintf(&b, "\nexport interface %sApi {\n", upperFirst(s.name))
		for _, m := range s.methods {
			if m.doc != "" {
				fmt.Fprintf(&b, "  /** %s */\n", strings.Join(strings.Fields(m.doc), " "))
			}
			fmt.Fprintf(&b, "  %s\n", m.signature)
		}
		b.WriteString("}\n")
	}
	b.WriteString("\n/** Each scope's methods, by the names they have on the wire. */\nexport const methods = {\n")
	for _, s := range scopes {
		var wires []string
		for _, m := range s.methods {
			wires = append(wires, "'"+m.wire+"'")
		}
		fmt.Fprintf(&b, "  %s: [%s],\n", s.name, strings.Join(wires, ", "))
	}
	b.WriteString("} as const\n")
	for _, f := range feeds {
		fmt.Fprintf(&b, "\n/** What each topic of the %s event feed carries. */\nexport interface %sEvents {\n", f.name, upperFirst(f.name))
		for _, t := range f.topics {
			fmt.Fprintf(&b, "  '%s': %s\n", t.topic, t.payload)
		}
		b.WriteString("}\n")
	}
	return b.Bytes()
}

func isNamed(t types.Type, pkg, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == pkg && named.Obj().Name() == name
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

// startsWithWord reports whether name begins with word as a whole word:
// GetCard starts with Get, Getaway doesn't.
func startsWithWord(name, word string) bool {
	rest, ok := strings.CutPrefix(name, word)
	return ok && (rest == "" || unicode.IsUpper(rune(rest[0])))
}

func lowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }
func upperFirst(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
