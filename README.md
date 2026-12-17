# Outpost

A fast, customizable standalone Windows desktop client for **Output Messenger**, built with Go and Wails v2 (WebView2).

Outpost connects directly to your Output Messenger server over XMPP—no official client needed in the background. If Output Messenger is installed on the same machine, Outpost stays compatible with its local chat logs, received files, and avatar cache.

## Quick Start

1. Grab the latest release from [Releases](https://github.com/angelolandingin-dev/outpost/releases):
   - **`Outpost-Setup-vX.Y.Z.exe`** — Standard Windows installer
   - **`Outpost-windows-amd64.exe`** — Portable single-file executable
2. Sign in with your Output Messenger **Server Host**, **Port** (`14121`), **Username**, and **Password**.

Built-in updates check GitHub Releases automatically and install in one click.

## Highlights

- **Full Messaging:** DMs, chat rooms, quote replies, edits, unsend, forwarding, starring, reactions, acknowledgements, typing indicators, and read receipts.
- **Files & Media:** Drag-and-drop or paste (`Ctrl+V`) files and screenshots with captions, inline image previews, and rendered Markdown previews.
- **Recently Opened Tabs:** Horizontal chat tab strip above the timeline so you can jump between active chats without switching sidebar views.
- **Buzz Alerts:** 6 synthesized sound effects (including crackling Thunder) and toggleable screen animations.
- **Deep Customization:** 14 dark/light themes, independent Accent & Background pickers, chat wallpapers with opt-in automatic color matching, layout/scale controls, and Custom CSS.
- **Profile Management:** Update your job title, email, phone, personal status message, and profile photo directly in Settings.

## Shortcuts

| Shortcut | Action |
| :--- | :--- |
| `Ctrl + K` | Quick jump / global search |
| `Ctrl + F` | Search current chat |
| `Alt + ↑ / ↓` | Previous / next conversation |
| `Ctrl + V` | Paste screenshot or file |
| `Shift + Enter` | New line in composer |
| `Esc` | Close modals and popovers |

## Under the Hood

- **Direct XMPP (`xmpp.go`):** Pure-Go XMPP client over TCP + `STARTTLS` (`SASL PLAIN`), handling Output Messenger's custom roster (`OM_6`), live presence snapshots (`cmd='46'`), receipts, and vCard updates.
- **File & Avatar Transfers:** Standard XEP-0096 / XEP-0065 SOCKS5 transfers through the server's file relay (`14127`), plus `cmd='102'` profile photo ZIP sync.
- **Shared Local Cache:** Reads `OMLog.db3` / `OM.db3` via safe SQLite snapshots (never locking the official client) using Output Messenger's per-account profile folder (`%APPDATA%\Output Messenger\<ServerCode>`) and shares `C:\ProgramData\Output Messenger\Profile\` for avatars.
- **Builds:** Pure-Go cross-compilation (`CGO_ENABLED=0`) + NSIS installer on GitHub Actions when a `v*` tag is pushed.
