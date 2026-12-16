// Package enumx provides a generator for generating enumeration related implementations.
//
// # How to Integrate
//
//	import _ "github.com/xoctopus/genx/devpkg/enumx"
//
//	ctx := genx.NewContext(&genx.Args{
//		Entrypoint: []string{entry},
//	})
//	_ = ctx.Execute(context.Background(), genx.Get()...)
//
// # Code Definition Conventions
//
//  1. Add `// +genx:enum` comment to your enumeration type.
//  2. Define a custom `int` type and use the `@enum` annotation in its comment
//     to configure the generator (e.g., `// @enum storage=text`).
//  3. Define constants for your type following the naming conventions below.
//
// Assuming your type is named `Status`, its prefix will be `STATUS` (UpperSnakeCase).
//
//   - Unknown Value:
//     Must be named exactly as `<PREFIX>_UNKNOWN`.
//     Example: `STATUS_UNKNOWN`
//
//   - Specific Values:
//     Must be named as `<PREFIX>__<NAME>` (using a double underscore `__`).
//     Example: `STATUS__ENABLED`
//
// The text description is extracted from the constant's comment.
// If no comment is provided, the `<NAME>` is used as the fallback text.
//
// # Annotations
//
//   - `@enum storage=<type>` (type doc): `int` (default) or `text`/`string`/`varchar`/`enum`.
//   - `@enum enum=<name>` (constant doc): overrides `String()` when `storage=enum`.
//   - `@enum map.<Method>=<Type>` (type doc) and `@enum map.<Method>=<Const>` (constant doc):
//     generates mapping methods to another enum type in the same package.
//   - `@enum ext.<Method>=<Text>` (constant doc): generates string attribute methods
//     (`string`, `text`, `value` are reserved).
//   - `@enum cat=<Const>` (constant doc): declares a single-parent catalog tree node and
//     generates `enumx.Catalog` (`Catalog() any`). Targets must be non-zero integer constants
//     in the same package. Zero/`*_UNKNOWN` constants cannot be annotated, each constant allows
//     at most one `@enum cat`, and package-wide cycles are rejected at generation time.
//
// Example:
//
//	// Status
//	// +genx:enum
//	type Status int8
//
//	const (
//		STATUS_UNKNOWN Status = iota
//		// STATUS__ENABLED 关闭
//		STATUS__ENABLED
//		// STATUS__DISABLED 开启
//		STATUS__DISABLED
//	)
package enumx
