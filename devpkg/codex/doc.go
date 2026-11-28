// Package codex provides a generator for generating error code related implementations.
//
// # How to Integrate Generator
//
//	import _ "github.com/xoctopus/genx/devpkg/codex"
//
//	ctx := genx.NewContext(&genx.Args{
//		Entrypoint: []string{entry},
//	})
//	_ = ctx.Execute(context.Background(), genx.Get("code")...)
//
// # Code Definition Conventions
//
//  1. Add `// +genx:code` on the error code type.
//  2. Define constants with `<PREFIX>_UNDEFINED` and `<PREFIX>__<NAME>` (see genx skill generator-codex.spec.md).
//  3. Optional HTTP mapping: on each constant doc, `// @code api=StatusBadRequest` or `// @code api=http=444`.
//     Invalid api values log a warning and omit that constant from CodeStatus(). Unannotated codes map to CodeStatus() 0; types with no api omit CodeStatus().
//  4. Optional title: on each constant doc, `// @code title=...` uses the given text, `// @code title` uses the doc title.
//     Unannotated codes map to CodeTitle() ""; types with no title omit CodeTitle().
//  5. Optional offset: start the constants from an offset, such as `CODE_UNDEFINED Code = iota + DomainOffset`,
//     to keep code values apart from other packages. Offsets are managed by the project. The underlying type
//     must hold the offset, and the offset constant must not be named `<PREFIX>__<NAME>`.
//
// # Generated Methods
//
//   - Message() string: `[<domain>:<value>] <doc title or NAME>`.
//   - CodeStatus() int: only if any constant has `@code api`, implementing codex.HasStatusCode.
//   - CodeKey() string: `<KEY_DOMAIN>::<NAME>`, `<KEY_DOMAIN>::UNDEFINED` for the undefined constant, implementing codex.HasKeyCode.
//   - CodeTitle() string: only if any constant has `@code title`, implementing codex.HasTitleCode.
//   - CodeValues() []any: all constants except the undefined one, implementing codex.CanBeCode.
//
// # Domain
//
// Optional type doc override: `// @code domain=MYDOMAIN`. Without it:
//
//   - Message() uses UPPER(package)::UPPER(TypeName).
//   - CodeKey() uses UPPER(package), so that keys read as `<PACKAGE>::<NAME>`.
//
// A package is expected to define one code type for its domain. Multiple code
// types in a package are allowed but not recommended: their keys share
// the same domain.
//
// Example:
//
//	// +genx:code
//	// @code domain=USER
//	type Code int8
//
//	const (
//		CODE_UNDEFINED Code = iota
//		// CODE__NOT_FOUND user not found
//		// @code api=StatusNotFound
//		// @code title
//		CODE__NOT_FOUND
//		// CODE__INVALID_NAME invalid name
//		// @code api=StatusBadRequest
//		// @code title=name must be 8-16 letters or digits
//		CODE__INVALID_NAME
//	)
package codex
