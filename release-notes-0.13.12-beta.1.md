> Prerelease. Stable remains v0.13.11.

## New

- Discord-style colored code formatting in fenced code blocks (` ```lang `), powered by offline vendored `highlight.js` (36 common languages including JS/TS, Python, Go, Rust, C/C++, C#, Java, Bash, SQL, HTML/XML, CSS, JSON, YAML, INI, Diff, and Markdown), plus `fix` and `log`/`http` shorthands.
- Discord-style ` ```ansi ` SGR color blocks supporting bold, underline, reset, foreground (`30`-`37`, `90`-`97`), and Solarized background (`40`-`47`, `100`-`107`) codes, accepting both raw ESC and typed escape notations (`\e[`, `\x1b[`, `\u001b[`, `\033[`).
- Dark and light theme syntax palettes across all Outpost themes. Unlabeled code blocks stay plain monospace, and Copy still copies clean text.

Everything else is unchanged from v0.13.11.
