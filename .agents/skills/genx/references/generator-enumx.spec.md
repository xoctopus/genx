# 枚举类型定义指南

## 枚举类型接口定义

参考 `github.com/xoctopus/x/enumx`

## 生成器接入方式

按照 `github.com/xoctopus/genx/devpkg/enumx` 约定接入

```shell
go doc github.com/xoctopus/genx/devpkg/enumx
```

## 选项指南

### 存储类型

如果 DB 按文本存储, 需要标注 `storage`

参见 `github.com/xoctopus/genx/devpkg/testdata/enumx/gender.go`

`@enum storage=...` 会影响数据库值的序列化和反序列化.

storage 默认: `int`
storage 可选: `text`, `string`, `varchar`, `enum`

### 枚举类型的映射关系

如果需要枚举类型和另外的枚举类型的映射关系, 则需要在类型定义注释中标注映射关系.

格式为 `@enum map.{映射方法名}={映射类型名}` 这里的映射类型必须是同一个包内的类型. 如果是其他包需要自行提前定义别名.

并在需要的枚举值注释中标注具体的映射关系.

格式为 `@enum map.{映射方法名}={映射值变量名}`

参见 `github.com/xoctopus/genx/devpkg/testdata/enumx/product_type.go`

### 枚举类型的扩展方法

如果需要枚举类型更多的映射方法, 则需要枚举值注释中标注具体的映射值. (映射方法返回值仅支持 `string`)

格式为 `@enum ext.{映射方法名}={字符串}`

注意 `string`, `text`, `value` 是 `@enum ext.` 保留字, 不会生成.

参见 `github.com/xoctopus/genx/devpkg/testdata/enumx/gender.go`

### 枚举分类树

如果需要为枚举常量声明单父分类树层级关系, 可以在枚举值注释中标注 `@enum cat`.

格式为 `@enum cat={父常量名}`. 同一枚举的不同常量可以指向同一个父类型, 也可以自引用当前枚举或指向同包内的其他枚举类型.

同包约束:

- 父常量必须是**同包内**已定义的非零整型常量 (与 `@enum map.` 约束一致); 如需关联其他包的枚举常量, 请先在同包声明常量别名.

生成期校验规则:

- 单父约束: 同一个枚举常量至多标注 1 条 `@enum cat`.
- 自身非零: `*_UNKNOWN` 及编译期整数值为 `0` 的常量不允许标注 `@enum cat`.
- 父节点有效且非零: 父常量必须存在, 且为编译期值非 `0` 的整型常量.
- 包内无环: 生成期收集同包内全部 `@enum cat` 边做环检测 (覆盖自环, 同枚举环, 跨枚举环), 成环时报错中止.

生成规则:

- 仅当枚举至少有一个常量标注了 `@enum cat` 时, 额外生成 `var _ enumx.Catalog = (*T)(nil)` 与 `Catalog() any` 方法 (未标注的常量及未知值返回 `nil`).
- 未标注 `@enum cat` 的枚举生成结果不受影响.
- 生成的枚举可直接配合 `github.com/xoctopus/x/enumx` 的 `Path`, `Ancestor[T]`, `IsDescendantOf`, `BuildTree` 使用.

参见 `github.com/xoctopus/genx/devpkg/testdata/enumx/catalog`

注意

- `@enum map.` 映射其他枚举类型
- `@enum ext.` 映射文本(string)
- `@enum cat=` 声明单父分类树父节点 (仅限同包非零整型常量)
- 如果 storage=enum, `@enum enum=...` 可以覆盖 `String` 方法的返回值.
  + 参见 `github.com/xoctopus/genx/devpkg/testdata/enumx/enable_status.go`