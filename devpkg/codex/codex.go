package codex

import (
	"context"
	"fmt"
	"go/constant"
	"go/types"
	"log"
	"strings"

	"github.com/xoctopus/pkgx/pkg/pkgx"
	"github.com/xoctopus/x/misc/must"
	"github.com/xoctopus/x/stringsx"

	"github.com/xoctopus/genx/pkg/docx"
	"github.com/xoctopus/genx/pkg/genx"
	s "github.com/xoctopus/genx/pkg/snippet"
)

type Error struct {
	name      string
	typ       types.Type
	domain    string // prefix of Message: `@code domain` if annotated, else UPPER(package)::UPPER(TypeName)
	keyDomain string // prefix of CodeKey: `@code domain` if annotated, else UPPER(package)
	undefined *pkgx.Constant
	list      []*pkgx.Constant
	statuses  map[*pkgx.Constant]string
	titles    map[*pkgx.Constant]string
}

func (e *Error) IsValid() bool {
	return e.undefined != nil && len(e.list) > 0
}

func (e *Error) add(c *pkgx.Constant) {
	name := c.Name()

	if name[0] != '_' {
		prefix := stringsx.UpperSnakeCase(e.name)
		if name == prefix+"_UNDEFINED" {
			e.undefined = c
			return
		}

		parts := strings.SplitN(name, "__", 2)
		if len(parts) == 2 && parts[0] == prefix {
			e.list = append(e.list, c)

			doc := docx.Parse(c.Doc())
			for annoName, annotations := range doc.Annotations() {
				if annoName != "code" {
					continue
				}
				for _, anno := range annotations {
					switch key := strings.ToLower(anno.Key()); key {
					case "api":
						if code, ok := ResolveStatusAnnoValue(anno.Value()); ok {
							e.statuses[c] = code
							continue
						}
						log.Printf(
							"[SkipErr] [genx:code]: invalid api annotation: [%s:@code api=%q]",
							name,
							anno.Value(),
						)
					case "title":
						title := strings.TrimSpace(anno.Value())
						if len(title) == 0 {
							title = doc.Title(name)
						}
						if len(title) == 0 {
							log.Printf("[SkipErr] [genx:code]: empty title: [%s:@code title]", name)
							continue
						}
						e.titles[c] = title
					}
				}
			}
		}
	}
}

// CodeMessageCases generates code snippet for error message cases
func (e *Error) CodeMessageCases(ctx context.Context) s.Snippet {
	ss := []s.Snippet{
		s.Compose(
			s.Indent(1),
			s.Block("case "),
			s.ExposeObjectUnsafe(ctx, e.undefined.Exposer()),
			s.Block(":"),
		),
		s.Compose(
			s.Indent(2),
			s.Block("return "),
			s.BlockRaw(fmt.Sprintf("[%s:%s] undefined", e.domain, e.undefined.Value())),
		),
	}
	for _, v := range e.list {
		doc := docx.Parse(v.Doc())
		msg := doc.Title(v.Name())
		if len(msg) == 0 {
			msg = strings.TrimPrefix(v.Name(), stringsx.UpperSnakeCase(v.TypeName())+"__")
		}
		ss = append(
			ss,
			s.Compose(
				s.Indent(1),
				s.Block("case "),
				s.ExposeObjectUnsafe(ctx, v.Exposer()),
				s.Block(": "),
			),
			s.Compose(
				s.Indent(2),
				s.Block("return "),
				s.BlockRaw(fmt.Sprintf("[%s:%s] %s", e.domain, v.Value(), msg)),
			),
		)
	}
	return s.Snippets(s.NewLine(1), ss...)
}

// CodeStatusCases generates code snippet for status cases of constants annotated by `@code api`
func (e *Error) CodeStatusCases(ctx context.Context) s.Snippet {
	ss := make([]s.Snippet, 0, len(e.statuses))

	for _, c := range e.list {
		if code, ok := e.statuses[c]; ok {
			ss = append(
				ss,
				s.Compose(
					s.Indent(1),
					s.Block("case "),
					s.ExposeObjectUnsafe(ctx, c.Exposer()),
					s.Block(": "),
				),
				s.Compose(
					s.Indent(2),
					s.BlockF("return %s", code),
				),
			)
		}
	}

	return s.Snippets(s.NewLine(1), ss...)
}

// CodeKeyCases generates code snippet for key cases: ${DOMAIN}::${KEY}
func (e *Error) CodeKeyCases(ctx context.Context) s.Snippet {
	ss := []s.Snippet{
		s.Compose(
			s.Indent(1),
			s.Block("case "),
			s.ExposeObjectUnsafe(ctx, e.undefined.Exposer()),
			s.Block(":"),
		),
		s.Compose(
			s.Indent(2),
			s.Block("return "),
			s.BlockRaw(e.keyDomain+"::UNDEFINED"),
		),
	}
	prefix := stringsx.UpperSnakeCase(e.name) + "__"
	for _, v := range e.list {
		ss = append(
			ss,
			s.Compose(
				s.Indent(1),
				s.Block("case "),
				s.ExposeObjectUnsafe(ctx, v.Exposer()),
				s.Block(":"),
			),
			s.Compose(
				s.Indent(2),
				s.Block("return "),
				s.BlockRaw(e.keyDomain+"::"+strings.TrimPrefix(v.Name(), prefix)),
			),
		)
	}
	return s.Snippets(s.NewLine(1), ss...)
}

// CodeTitleCases generates code snippet for title cases of constants annotated by `@code title`
func (e *Error) CodeTitleCases(ctx context.Context) s.Snippet {
	ss := make([]s.Snippet, 0, len(e.titles))
	for _, v := range e.list {
		title, ok := e.titles[v]
		if !ok {
			continue
		}
		ss = append(
			ss,
			s.Compose(
				s.Indent(1),
				s.Block("case "),
				s.ExposeObjectUnsafe(ctx, v.Exposer()),
				s.Block(":"),
			),
			s.Compose(
				s.Indent(2),
				s.Block("return "),
				s.BlockRaw(title),
			),
		)
	}
	return s.Snippets(s.NewLine(1), ss...)
}

// CodeValues generates code snippet of code value list, excluding undefined
func (e *Error) CodeValues(ctx context.Context) s.Snippet {
	ss := make([]s.Snippet, 0, len(e.list))
	for _, v := range e.list {
		ss = append(
			ss,
			s.Compose(s.Indent(2), s.ExposeObjectUnsafe(ctx, v.Exposer()), s.Block(",")),
		)
	}
	return s.Snippets(s.NewLine(1), ss...)
}

func NewErrors(g genx.Context) *Errors {
	es := &Errors{
		p: g.Package(),
		e: make(map[types.Type]*Error),
	}

	for elem := range es.p.Constants().Elements() {
		typ := elem.Type()
		named, ok := typ.(*types.Named)
		if !ok {
			continue
		}
		// code types must be declared in this package, skip consts of foreign
		// named types, such as `time.Duration`
		if pkg := named.Obj().Pkg(); pkg == nil || pkg.Path() != es.p.Unwrap().Path() {
			continue
		}
		if elem.Value().Kind() != constant.Int {
			continue
		}

		if _, ok := es.e[typ]; !ok {
			te := es.p.TypeNames().ElementByName(elem.TypeName())
			must.BeTrueF(te != nil,
				"typename not found: %s. [TYPE:%s]",
				elem.TypeName(), typ.String(),
			)

			keyDomain := stringsx.UpperSnakeCase(es.p.Unwrap().Name())
			domain := keyDomain + "::" + stringsx.UpperSnakeCase(elem.TypeName())

			doc := docx.Parse(te.Doc())
			if annotations, ok := doc.AnnotationsByName(identifier); ok {
				for _, anno := range annotations {
					switch strings.ToLower(anno.Key()) {
					case "domain":
						domain = anno.Value()
						keyDomain = domain
					}
				}
			}

			es.e[typ] = &Error{
				typ:       typ,
				domain:    domain,
				keyDomain: keyDomain,
				name:      elem.TypeName(),
				list:      make([]*pkgx.Constant, 0),
				statuses:  make(map[*pkgx.Constant]string),
				titles:    make(map[*pkgx.Constant]string),
			}
		}
		es.e[typ].add(elem)
	}
	return es
}

type Errors struct {
	p pkgx.Package
	e map[types.Type]*Error
}

func (es *Errors) Resolve(t types.Type) (*Error, bool) {
	if _, ok := t.(*types.Named); !ok {
		return nil, false
	}
	e, ok := es.e[t]
	return e, ok
}
