<h1 align="center">GOUI SourceView</h1>

<p align="center">A native code editor for Go applications</p>

<p align="center"><a href="doc/README_CN.md">中文</a></p>

GOUI SourceView brings source code editing to [GOUI](https://github.com/golang-gui/goui)
applications, with syntax highlighting, completion, matching brackets, and Modern
light/dark appearances. It supports both imperative and declarative integration.

The project is under active development. [v0.6.0](https://github.com/golang-gui/goui-sourceview/releases/tag/v0.6.0)
is available; see the [release notes](doc/ReleaseV060.md) for changes and migration.

The development checkout uses GOUI `v0.8.2-0.20261125020825-b2543994430b`, a downloadable
revision with shared popovers, focused input-method refresh and nested presentation
hosts. A local GOUI checkout is optional. See the [integration update](doc/PlanGOUIUpdate20261125.md).
The installation below applies to released v0.6.0 with GOUI v0.8.0.

## Installation

Requires Go 1.24 or newer and GOUI v0.8.0, which Go downloads automatically.
A separate GOUI checkout or workspace is optional for development. The dependency
includes the typed input, Surface and shared transient contracts used here;
see the [upgrade record](doc/PlanGOUIV080.md).

Install v0.6.0:

```sh
go get github.com/golang-gui/goui-sourceview/sourceview@v0.6.0
```

Import the imperative API from its subpackage:

```go
import source "github.com/golang-gui/goui-sourceview/sourceview"
```

The `ui`, `language` and `scheme` paths are unchanged. When migrating from v0.5.0,
replace the old root import with the path above; no local workspace is required.
See the [release notes](doc/ReleaseV060.md) for the API changes.

SourceView owns its text model, history and paragraph caches. Use `Document`
directly in place of `Document.Model()` / `NewDocumentWithModel`; use SourceView
`TextRange`, `TextSelection`, `TextEdit` and `TextChange` (also available in `ui`).
See the [editor core design](doc/DesignEditorCore.md).

## Features

- **Syntax highlighting** for JSON/JSONC, JSON Lines, XML, HTML, Markdown, TOML, YAML, Shell,
  HTTP, Protobuf, Makefile, CMake, Nginx, INI, Dockerfile, SQL, Go, Python,
  JavaScript, TypeScript, JSX, TSX, CSS, C, C++, Java, Rust, C#, Lua, PowerShell, Ruby, PHP,
  Kotlin, Swift, Dart, R, Zig, Objective-C, Objective-C++, Scala, Perl, Diff/Patch, Windows Batch,
  HCL/Terraform, GraphQL, SCSS, Less, Dotenv, Java Properties, Git Ignore/Attributes,
  Starlark, Groovy, Go Template, Jinja2, systemd unit, Desktop Entry, Nix, jq, PromQL,
  F#, Elixir, Erlang, Julia, Clojure, Haskell, OCaml, CSV, TSV, AsciiDoc, reStructuredText, TeX/LaTeX, BibTeX, gettext PO/POT, EditorConfig, JSON5, EDN, Git config, SSH config, crontab, Mermaid, Graphviz DOT and Go module/workspace/checksum files.
- **Mixed documents** with highlighted Markdown metadata and code fences, plus HTML, XML, YAML and TOML template hosts.
- **Folding and navigation** for structured documents, common code languages, Markdown headings and code fences, with independent external fold snapshots.
- **Editing assistance** with smart indentation, whitespace markers, indent guides and rulers.
- **Multiple cursors and column selection** with configurable mouse/keyboard gestures, occurrence commands and selection undo.
- **Save points and view states** with document modified notifications and same-revision selection/viewport restoration.
- **Special characters** with optional native-cluster markers and Unicode tooltips.
- **Code editing** with Unicode and structural selection, word-part navigation, clipboard, undo/redo, reindentation and cleanup commands.
- **Line marks and minimap** with breakpoint/bookmark presentation, execution lines and color-block navigation.
- **External analysis** with independent highlight/fold snapshots and completion refresh.
- **Inline suggestions** with optional host-provided single-line/multiline ghost text, Tab acceptance, Escape dismissal and single-edit undo.
- **Completion and brackets** with suggestions, automatic pairs, matching-bracket navigation and linked tag names.
- **Custom languages** with application-defined highlighting, editing rules and completion.
- **Find and replace** in a floating panel, with multiline queries, regular expressions, capture replacements and selection scopes.
- **Light and dark appearances** with syntax colors preserved in selections.
- **Multilingual controls** with editor menus and find/replace available in eight languages.

## Screenshots

Modern Light — JSON

<img src="doc/images/editor-light.png" alt="GOUI SourceView editing JSON in Modern Light">

Modern Dark — HTML

<img src="doc/images/editor-dark.png" alt="GOUI SourceView editing HTML in Modern Dark">

Screenshots from the example running on Linux.

## Build with an AI coding assistant

The [SourceView application development Skill](skills/goui-sourceview-app/SKILL.md)
helps your AI integrate the editor and customize highlighting, editing rules, and completion.
To install it, tell your AI:

> Install the SourceView application development skill following https://github.com/golang-gui/goui-sourceview/blob/main/skills/INSTALL.md.

The [installation guide](skills/INSTALL.md) uses your tool's native skill mechanism.
Tools without Skill support can read the development guide directly. Installing the Skill does
not install or upgrade your application's Go dependencies.

## Try the example

Requires Go 1.24 or newer. Follow the [example guide](example/README.md) to prepare
the development environment, then run from the repository root:

```sh
go run ./example/editor
```

The example includes editable samples for every built-in language, search and completion, and lets you switch
between light and dark appearances. A [declarative example](example/declarative) and a [custom Markdown editor](example/markdown) are also available.

## License

[MIT](LICENSE)
