
<a name="HEAD"></a>
## [HEAD](https://github.com/xoctopus/genx/compare/v0.4.5...HEAD)

> 2026-12-16

### Fix

* **enumx:** fix inverted fmt.Sscanf error check in generated Parse


<a name="v0.4.5"></a>
## [v0.4.5](https://github.com/xoctopus/genx/compare/v0.4.4...v0.4.5)

> 2026-12-13

### Fix

* **enumx:** key per-option mappings by mapping name


<a name="v0.4.4"></a>
## [v0.4.4](https://github.com/xoctopus/genx/compare/v0.4.3...v0.4.4)

> 2026-11-30


<a name="v0.4.3"></a>
## [v0.4.3](https://github.com/xoctopus/genx/compare/v0.4.2...v0.4.3)

> 2026-11-29

### Docs

* update CHANGELOG

### BREAKING CHANGE


- CodeIdentifier() is generated as CodeKey().


<a name="v0.4.2"></a>
## [v0.4.2](https://github.com/xoctopus/genx/compare/v0.4.1...v0.4.2)

> 2026-11-11

### BREAKING CHANGE


generated identifiers change from <domain>__<NAME> to <DOMAIN>::<KEY>, e.g. TESTDATA::CODE__ERROR1 -> TESTDATA::ERROR1 and USER__NOT_FOUND -> USER::NOT_FOUND


<a name="v0.4.1"></a>
## [v0.4.1](https://github.com/xoctopus/genx/compare/v0.4.0...v0.4.1)

> 2026-10-29

### Chore

* update CHANGELOG
* bump go to 1.27.3 and refresh Makefile, CI and lint config

### Docs

* update CHANGELOG

### Feat

* **codex:** generate CodeIdentifier, CodeHint and CodeValues


<a name="v0.4.0"></a>
## [v0.4.0](https://github.com/xoctopus/genx/compare/v0.3.9...v0.4.0)

> 2026-10-15

### Chore

* **deps:** bump github.com/xoctopus/x from 0.5.8 to 0.5.9
* **deps:** bump golang.org/x/tools from 0.49.0 to 0.51.0

### Docs

* **skills:** add business-repo onboarding for gen and skill-install

### Feat

* **codex:** generate StatusCode from [@code](https://github.com/code) api on error constants


<a name="v0.3.9"></a>
## [v0.3.9](https://github.com/xoctopus/genx/compare/v0.3.8...v0.3.9)

> 2026-09-05

### Docs

* **skills:** genx SKILL.md description formating


<a name="v0.3.8"></a>
## [v0.3.8](https://github.com/xoctopus/genx/compare/v0.3.7...v0.3.8)

> 2026-08-28

### Chore

* bump Go to 1.27.0
* **deps:** bump golang.org/x/mod from 0.38.0 to 0.40.0 ([#23](https://github.com/xoctopus/genx/issues/23))


<a name="v0.3.7"></a>
## [v0.3.7](https://github.com/xoctopus/genx/compare/v0.3.6...v0.3.7)

> 2026-08-20


<a name="v0.3.6"></a>
## [v0.3.6](https://github.com/xoctopus/genx/compare/v0.3.5...v0.3.6)

> 2026-08-18

### Perf

* **genx:** speed up codegen with reused generators and unsafe expose


<a name="v0.3.5"></a>
## [v0.3.5](https://github.com/xoctopus/genx/compare/v0.3.4...v0.3.5)

> 2026-08-06

### Feat

* **pkgx:** single [@enum](https://github.com/enum) enum=... annotation for database enum value


<a name="v0.3.4"></a>
## [v0.3.4](https://github.com/xoctopus/genx/compare/v0.3.3...v0.3.4)

> 2026-08-04

### Doc

* add generator documents


<a name="v0.3.3"></a>
## [v0.3.3](https://github.com/xoctopus/genx/compare/v0.3.2...v0.3.3)

> 2026-07-30

### Doc

* update .agents

### Fix

* **agent:** .gitignore location


<a name="v0.3.2"></a>
## [v0.3.2](https://github.com/xoctopus/genx/compare/v0.3.1...v0.3.2)

> 2026-07-30

### Doc

* skills and more documents

### Feat

* **agent:** add agent skills installation

### Fix

* **agent:** GOMODCACHE default value
* **agent:** GOMODCACHE default value

### Test

* add unit test


<a name="v0.3.1"></a>
## [v0.3.1](https://github.com/xoctopus/genx/compare/v0.3.0...v0.3.1)

> 2026-07-28

### Feat

* **devpkg:** use docx for annotation parsing and add agents


<a name="v0.3.0"></a>
## [v0.3.0](https://github.com/xoctopus/genx/compare/v0.2.9...v0.3.0)

> 2026-07-23

### Fix

* **devpkg:** generator version


<a name="v0.2.9"></a>
## [v0.2.9](https://github.com/xoctopus/genx/compare/v0.2.8...v0.2.9)

> 2026-07-23

### Chore

* generators exported


<a name="v0.2.8"></a>
## [v0.2.8](https://github.com/xoctopus/genx/compare/v0.2.7...v0.2.8)

> 2026-07-23

### Feat

* generator version


<a name="v0.2.7"></a>
## [v0.2.7](https://github.com/xoctopus/genx/compare/v0.2.6...v0.2.7)

> 2026-07-21

### Feat

* **devpkg:** gen uintstr


<a name="v0.2.6"></a>
## [v0.2.6](https://github.com/xoctopus/genx/compare/v0.2.5...v0.2.6)

> 2026-07-21

### Test

* more example


<a name="v0.2.5"></a>
## [v0.2.5](https://github.com/xoctopus/genx/compare/v0.2.4...v0.2.5)

> 2026-07-20

### Chore

* remove ptrx.Ptr dependency
* **deps:** bump lint actions

### Feat

* **devpkg:** gen contextx


<a name="v0.2.4"></a>
## [v0.2.4](https://github.com/xoctopus/genx/compare/v0.2.3...v0.2.4)

> 2026-07-17

### Refactor

* migrate document parsing to public pkg/docx


<a name="v0.2.3"></a>
## [v0.2.3](https://github.com/xoctopus/genx/compare/v0.2.2-rc2...v0.2.3)

> 2026-07-16

### Refactor

* migrate to directive-based generation and integrate docx/v2


<a name="v0.2.2-rc2"></a>
## [v0.2.2-rc2](https://github.com/xoctopus/genx/compare/v0.2.2-rc1...v0.2.2-rc2)

> 2026-06-15

### Chore

* skip annotations and directives from runtime doc


<a name="v0.2.2-rc1"></a>
## [v0.2.2-rc1](https://github.com/xoctopus/genx/compare/v0.2.1...v0.2.2-rc1)

> 2026-06-07

### Chore

* fmt code

### Feat

* generate enumx.EnumValues


<a name="v0.2.1"></a>
## [v0.2.1](https://github.com/xoctopus/genx/compare/v0.2.0...v0.2.1)

> 2026-03-17

### Chore

* go fix for mordernization

### Fix

* **snippet:** ImportTracker for key,elem,ins,outs,fields,methods,typeargs etc


<a name="v0.2.0"></a>
## [v0.2.0](https://github.com/xoctopus/genx/compare/v0.1.16...v0.2.0)

> 2026-03-08

### Chore

* use errors.AsType to assert error


<a name="v0.1.16"></a>
## [v0.1.16](https://github.com/xoctopus/genx/compare/v0.1.15...v0.1.16)

> 2026-01-07

### Fix

* doc gen skip types.Alias


<a name="v0.1.15"></a>
## [v0.1.15](https://github.com/xoctopus/genx/compare/v0.1.14...v0.1.15)

> 2026-01-05

### Chore

* format config and regen
* **deps:** bump actions/checkout from 4 to 6 ([#1](https://github.com/xoctopus/genx/issues/1))
* **deps:** bump actions/setup-go from 5 to 6 ([#2](https://github.com/xoctopus/genx/issues/2))
* **deps:** bump codecov/codecov-action from 4 to 5 ([#3](https://github.com/xoctopus/genx/issues/3))
* **deps:** bump github.com/xoctopus/x from 0.2.10 to 0.2.11 ([#4](https://github.com/xoctopus/genx/issues/4))


<a name="v0.1.14"></a>
## [v0.1.14](https://github.com/xoctopus/genx/compare/v0.1.13...v0.1.14)

> 2026-01-04

### Chore

* update dependencies


<a name="v0.1.13"></a>
## [v0.1.13](https://github.com/xoctopus/genx/compare/v0.1.12...v0.1.13)

> 2026-01-04

### Chore

* update dependencies


<a name="v0.1.12"></a>
## [v0.1.12](https://github.com/xoctopus/genx/compare/v0.1.11...v0.1.12)

> 2026-01-04

### Ci

* fix ci.yml

### Fix

* **genx:** check empty doc


<a name="v0.1.11"></a>
## [v0.1.11](https://github.com/xoctopus/genx/compare/v0.1.10...v0.1.11)

> 2025-12-31

### Feat

* generator aggregation/global mode and dox devpkg


<a name="v0.1.10"></a>
## [v0.1.10](https://github.com/xoctopus/genx/compare/v0.1.9...v0.1.10)

> 2025-12-30

### Chore

* add linter and fixing


<a name="v0.1.9"></a>
## [v0.1.9](https://github.com/xoctopus/genx/compare/v0.1.8...v0.1.9)

> 2025-12-28

### Feat

* **devpkg:** use unsafe exposer for speeding generating


<a name="v0.1.8"></a>
## [v0.1.8](https://github.com/xoctopus/genx/compare/v0.1.7...v0.1.8)

> 2025-12-27

### Feat

* use ArgExposeUnsafe to skip validation of package and type arguments


<a name="v0.1.7"></a>
## [v0.1.7](https://github.com/xoctopus/genx/compare/v0.1.6...v0.1.7)

> 2025-12-24

### Feat

* add ArgExposeUnsafe to skip validation of package and type arguments


<a name="v0.1.6"></a>
## [v0.1.6](https://github.com/xoctopus/genx/compare/v0.1.5...v0.1.6)

> 2025-12-23

### Feat

* add ExposeUnsafe to skip validation of package and type arguments


<a name="v0.1.5"></a>
## [v0.1.5](https://github.com/xoctopus/genx/compare/v0.1.4...v0.1.5)

> 2025-12-22

### Feat

* Context with global Packages


<a name="v0.1.4"></a>
## [v0.1.4](https://github.com/xoctopus/genx/compare/v0.1.3...v0.1.4)

> 2025-12-04

### Chore

* fit generated file pattern


<a name="v0.1.3"></a>
## [v0.1.3](https://github.com/xoctopus/genx/compare/v0.1.2...v0.1.3)

> 2025-12-03

### Chore

* bump dependencies and adaption


<a name="v0.1.2"></a>
## [v0.1.2](https://github.com/xoctopus/genx/compare/v0.1.1...v0.1.2)

> 2025-12-03

### Feat

* migrate codex,enumx devpkg to here
* dumper.Tracker.TrackCustom


<a name="v0.1.1"></a>
## [v0.1.1](https://github.com/xoctopus/genx/compare/v0.1.0...v0.1.1)

> 2025-12-02

### Chore

* bump dependencies and adaption
* bump dependencies
* bump dependencies
* bump dependencies and adaption
* bump dependencies and adaption
* bump dependencies and update Makefile
* bump dependencies and adaption
* bump dependencies and adaption

### Feat

* **snippet:** add Placeholder for empty argument

### Fix

* type parameter assertion|Strings|IsNil

### Refact

* moving ./devpkg/errorx => xoctopus/errx/devpkg/codex


<a name="v0.1.0"></a>
## v0.1.0

> 2025-10-23

### Chore

* add LICENSE and gitignore
* **deps:** bump dependencies
* **deps:** bump dependencies
* **deps:** bump dependencies and adaption
* **deps:** bump dependencies and adaption
* **snippet:** combine segments of template

### Doc

* add README

### Feat

* **dumper:** alias imports
* **snippet:** remove dependence of enumx

### Fix

* genpkg
* **snippet:** fix segment offset

### Test

* **genx:** add unit test
* **snippet:** add unit test

