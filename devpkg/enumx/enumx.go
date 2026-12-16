package enumx

import (
	"context"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/xoctopus/pkgx/pkg/pkgx"
	"github.com/xoctopus/x/misc/must"
	"github.com/xoctopus/x/stringsx"

	"github.com/xoctopus/genx/pkg/docx"
	"github.com/xoctopus/genx/pkg/genx"
	s "github.com/xoctopus/genx/pkg/snippet"
)

type option struct {
	name  string
	enum  string
	text  string
	value *pkgx.Constant

	hasCat bool
	catRaw string
	catObj *types.Const

	mapping map[string]string
	extends map[string]string
}

func (o *option) quotes() []string {
	quotes := []string{strconv.Quote(o.name)}
	if len(o.enum) > 0 {
		quotes = append(quotes, strconv.Quote(o.enum))
	}
	return quotes
}

type Enum struct {
	typ     types.Type
	key     string
	unknown *pkgx.Constant
	options []*option

	storage string

	mapping map[string]string
	extends map[string]bool
}

func (e *Enum) IsValid() bool {
	return e.unknown != nil || len(e.options) > 0
}

// HasCatalog reports whether any option in the enum defines a @enum cat parent.
func (e *Enum) HasCatalog() bool {
	for _, o := range e.options {
		if o.catObj != nil {
			return true
		}
	}
	return false
}

// add adds option
func (e *Enum) add(c *pkgx.Constant) {
	if name := c.Name(); name != "_" {
		prefix := stringsx.UpperSnakeCase(e.key)
		doc := docx.Parse(c.Doc())

		if name == prefix+"_UNKNOWN" {
			if annotations, ok := doc.AnnotationsByName(identifier); ok {
				for _, anno := range annotations {
					must.BeTrueF(
						anno.Key() != "cat",
						"enumx: %s cannot have @enum cat annotation (unknown/zero constant)",
						c.Name(),
					)
				}
			}
			e.unknown = c
			return
		}

		before, suffix, found := strings.Cut(name, "__")
		if !found || before != prefix {
			return
		}

		o := &option{
			value:   c,
			name:    suffix,
			text:    doc.Title(c.Name()),
			mapping: make(map[string]string),
			extends: make(map[string]string),
		}

		e.options = append(e.options, o)

		if annotations, ok := doc.AnnotationsByName(identifier); ok {
			for _, anno := range annotations {
				if anno.Key() == "enum" {
					o.enum = anno.Value()
					continue
				}
				if anno.Key() == "cat" {
					must.BeTrueF(!o.hasCat, "enumx: %s has multiple @enum cat annotations", c.Name())
					must.BeTrueF(
						c.Value() != nil && constant.Sign(c.Value()) != 0,
						"enumx: %s cannot have @enum cat annotation because its value is zero",
						c.Name(),
					)
					target := strings.TrimSpace(anno.Value())
					must.BeTrueF(target != "", "enumx: %s has empty @enum cat target", c.Name())
					o.hasCat = true
					o.catRaw = target
					continue
				}
				method, key, found := strings.Cut(anno.Key(), ".")
				if !found {
					continue
				}
				k := strings.ToLower(key)
				if k == "string" || k == "value" || k == "text" {
					continue
				}
				switch strings.ToLower(method) {
				case "map":
					if _, ok := e.mapping[key]; ok {
						o.mapping[key] = anno.Value()
					}
				case "ext":
					k = stringsx.UpperCamelCase(key)
					e.extends[k] = true
					o.extends[k] = anno.Value()
				default:
				}
			}
		}
	}
}

// Values generates code snippet of const value list
func (e *Enum) Values(ctx context.Context) s.Snippet {
	ss := make([]s.Snippet, 0)
	for _, v := range e.options {
		expose := s.ExposeObjectUnsafe(ctx, v.value.Exposer())
		ss = append(
			ss,
			s.Compose(s.Indent(2), expose, s.Block(",")),
		)
	}
	return s.Snippets(s.NewLine(1), ss...)
}

// ValueToStringCases generates code snippet cases from enum value to string
func (e *Enum) ValueToStringCases(ctx context.Context) s.Snippet {
	ss := make([]s.Snippet, 0)
	for _, v := range e.options {
		name := v.name
		if len(v.enum) > 0 && e.storage == "enum" {
			name = v.enum
		}
		expose := s.ExposeObjectUnsafe(ctx, v.value.Exposer())
		ss = append(
			ss,
			s.Compose(s.Indent(1), s.Block("case "), expose, s.Block(":")),
			s.Compose(s.Indent(2), s.BlockF("return %q", name)),
		)
	}
	return s.Snippets(s.NewLine(1), ss...)
}

// StringToValueCases generates code snippet cases from string to const value
func (e *Enum) StringToValueCases(ctx context.Context) s.Snippet {
	ss := make([]s.Snippet, 0)

	for _, o := range e.options {
		ss = append(
			ss,
			s.Compose(s.Indent(1), s.BlockF("case %s:", strings.Join(o.quotes(), ", "))),
			s.Compose(s.Indent(2), s.Block("return "), s.Block(o.value.Name()), s.Block(", nil")),
		)
	}

	return s.Snippets(s.NewLine(1), ss...)
}

// ValueToTextCases generates code snippet cases from enum value to text
func (e *Enum) ValueToTextCases(ctx context.Context) s.Snippet {
	ss := make([]s.Snippet, 0)
	for _, v := range e.options {
		text := v.text
		if len(text) == 0 || text == v.value.Name() {
			text = v.name
		}
		expose := s.ExposeObjectUnsafe(ctx, v.value.Exposer())
		ss = append(
			ss,
			s.Compose(s.Indent(1), s.Block("case "), expose, s.Block(":")),
			s.Compose(s.Indent(2), s.BlockF("return %q", text)),
		)
	}
	return s.Snippets(s.NewLine(1), ss...)
}

func (e *Enum) ExtendKeys() []string {
	extends := slices.Collect(maps.Keys(e.extends))
	sort.Strings(extends)
	return extends
}

func (e *Enum) ExtendAttributes(ctx context.Context, name string) s.Snippet {
	ss := make([]s.Snippet, 0)

	ss = append(
		ss,
		s.Comments(fmt.Sprintf("%s describes %s attribute", name, name)),
		s.Compose(s.Block("func (v "), s.IdentTT(ctx, e.typ), s.BlockF(") %s() string {", name)),
		s.Compose(s.Indent(1), s.Block("switch v {")),
	)

	for _, v := range e.options {
		expose := s.ExposeObjectUnsafe(ctx, v.value.Exposer())
		ss = append(
			ss,
			s.Compose(s.Indent(1), s.Block("case "), expose, s.Block(":")),
			s.Compose(s.Indent(2), s.BlockF("return %q", v.extends[name])),
		)
	}

	ss = append(
		ss,
		s.Compose(s.Indent(1), s.Block("default:")),
		s.Compose(s.Indent(2), s.BlockF("return %q", "")),
		s.Compose(s.Indent(1), s.Block("}")),
		s.Compose(s.Block("}\n")),
	)

	return s.Snippets(s.NewLine(1), ss...)
}

func (e *Enum) MappingKeys() []string {
	mappings := slices.Collect(maps.Keys(e.mapping))
	sort.Strings(mappings)
	return mappings
}

func (e *Enum) MappingAttributes(ctx context.Context, name string) s.Snippet {
	f := func(kind, value string) s.Snippet {
		if len(value) == 0 {
			return s.BlockF("return *new(%s)", kind)
		}
		return s.BlockF("return %s(%s)", kind, value)
	}

	ss := make([]s.Snippet, 0)
	kind := e.mapping[name]

	ss = append(
		ss,
		s.Comments(fmt.Sprintf("%s describes %s attribute", name, kind)),
		s.Compose(s.Block("func (v "), s.IdentTT(ctx, e.typ), s.BlockF(") %s() %s {", name, kind)),
		s.Compose(s.Indent(1), s.Block("switch v {")),
	)

	for _, v := range e.options {
		expose := s.ExposeObjectUnsafe(ctx, v.value.Exposer())
		ss = append(
			ss,
			s.Compose(s.Indent(1), s.Block("case "), expose, s.Block(":")),
			s.Compose(s.Indent(2), f(kind, v.mapping[name])),
		)
	}

	ss = append(
		ss,
		s.Compose(s.Indent(1), s.Block("default:")),
		s.Compose(s.Indent(2), f(kind, "")),
		s.Compose(s.Indent(1), s.Block("}")),
		s.Compose(s.Block("}\n")),
	)

	return s.Snippets(s.NewLine(1), ss...)
}

// Catalog generates compile-time enumx.Catalog assertion and Catalog() method.
func (e *Enum) Catalog(ctx context.Context, pkgid string) s.Snippet {
	ss := make([]s.Snippet, 0)

	ident := s.IdentTT(ctx, e.typ)
	catalogIface := s.ExposeUnsafe(ctx, pkgid, "Catalog")

	ss = append(
		ss,
		s.Compose(s.Block("var _ "), catalogIface, s.Block(" = (*"), ident, s.Block(")(nil)\n")),
		s.Comments("Catalog implements enumx.Catalog"),
		s.Compose(s.Block("func (v "), ident, s.Block(") Catalog() any {")),
		s.Compose(s.Indent(1), s.Block("switch v {")),
	)

	for _, v := range e.options {
		if v.catObj == nil {
			continue
		}
		expose := s.ExposeObjectUnsafe(ctx, v.value.Exposer())
		var target s.Snippet
		if ast.IsExported(v.catObj.Name()) {
			target = s.ExposeObjectUnsafe(ctx, v.catObj)
		} else {
			target = s.Block(v.catObj.Name())
		}
		ss = append(
			ss,
			s.Compose(s.Indent(1), s.Block("case "), expose, s.Block(":")),
			s.Compose(s.Indent(2), s.Block("return "), target),
		)
	}

	ss = append(
		ss,
		s.Compose(s.Indent(1), s.Block("default:")),
		s.Compose(s.Indent(2), s.Block("return nil")),
		s.Compose(s.Indent(1), s.Block("}")),
		s.Compose(s.Block("}\n")),
	)

	return s.Snippets(s.NewLine(1), ss...)
}

func NewEnums(g genx.Context) *Enums {
	es := &Enums{
		e: make(map[types.Type]*Enum),
		p: g.Package(),
	}
	order := make([]*Enum, 0)

	// Elements has been ordered by node(position)
	for elem := range es.p.Constants().Elements() {
		typ := elem.Type()
		named, ok := typ.(*types.Named)
		if !ok {
			continue
		}
		if elem.Value().Kind() != constant.Int {
			continue
		}
		if pkg := named.Obj().Pkg(); pkg == nil || pkg.Path() != es.p.Unwrap().Path() {
			continue
		}

		if _, ok := es.e[typ]; !ok {
			v := &Enum{
				typ:     typ,
				key:     elem.TypeName(),
				options: make([]*option, 0),
				mapping: make(map[string]string),
				extends: make(map[string]bool),
			}
			es.e[typ] = v
			order = append(order, v)

			x := es.p.TypeNames().ElementByName(elem.TypeName())
			doc := docx.Parse(x.Doc())

			if annotations, ok := doc.AnnotationsByName(identifier); ok {
				for _, anno := range annotations {
					method, key, found := strings.Cut(anno.Key(), ".")
					if found {
						switch strings.ToLower(method) {
						case "map":
							v.mapping[key] = anno.Value()
						}
					} else {
						switch method {
						case "storage":
							v.storage = strings.ToLower(anno.Value())
						}
					}
				}
			}
		}
		es.e[typ].add(elem)
	}
	es.validateCatalogs(order)
	return es
}

type Enums struct {
	p pkgx.Package
	e map[types.Type]*Enum
}

func (es *Enums) validateCatalogs(order []*Enum) {
	scope := es.p.Unwrap().Scope()

	// Pass 1: resolve and validate same-package parent constants.
	for _, e := range order {
		for _, o := range e.options {
			if !o.hasCat {
				continue
			}
			must.BeTrueF(
				!strings.Contains(o.catRaw, "."),
				"enumx: %s @enum cat target %q must be a constant in the same package",
				o.value.Name(), o.catRaw,
			)
			obj := scope.Lookup(o.catRaw)
			must.BeTrueF(
				obj != nil,
				"enumx: %s @enum cat target %q not found",
				o.value.Name(), o.catRaw,
			)
			cObj, ok := obj.(*types.Const)
			must.BeTrueF(
				ok,
				"enumx: %s @enum cat target %q is not a constant",
				o.value.Name(), o.catRaw,
			)
			must.BeTrueF(
				cObj.Val() != nil && cObj.Val().Kind() == constant.Int,
				"enumx: %s @enum cat target %q must be an integer constant",
				o.value.Name(), o.catRaw,
			)
			must.BeTrueF(
				constant.Sign(cObj.Val()) != 0,
				"enumx: %s @enum cat target %q cannot have zero value",
				o.value.Name(), o.catRaw,
			)
			o.catObj = cObj
		}
	}

	// Pass 2: detect cycles across all enums in the package.
	parentOf := make(map[*types.Const]*types.Const)
	nodes := make([]*types.Const, 0)
	for _, e := range order {
		for _, o := range e.options {
			if o.catObj != nil {
				c := o.value.Exposer()
				parentOf[c] = o.catObj
				nodes = append(nodes, c)
			}
		}
	}

	state := make(map[*types.Const]uint8, len(nodes))
	for _, start := range nodes {
		if state[start] != 0 {
			continue
		}
		var trail []*types.Const
		for cur := start; cur != nil; {
			switch state[cur] {
			case 1:
				idx := slices.Index(trail, cur)
				cycle := make([]string, 0, len(trail)-idx+1)
				for _, n := range trail[idx:] {
					cycle = append(cycle, n.Name())
				}
				cycle = append(cycle, cur.Name())
				must.BeTrueF(false, "enumx: catalog cycle detected: %s", strings.Join(cycle, " -> "))
			case 2:
				cur = nil
			default:
				state[cur] = 1
				trail = append(trail, cur)
				cur = parentOf[cur]
			}
		}
		for _, n := range trail {
			state[n] = 2
		}
	}
}

func (es *Enums) Resolve(t types.Type) (*Enum, bool) {
	if _, ok := t.(*types.Named); !ok {
		return nil, false
	}
	e, ok := es.e[t]
	return e, ok
}
