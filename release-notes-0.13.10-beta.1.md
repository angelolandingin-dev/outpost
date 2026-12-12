> Prerelease. Stable remains v0.13.9.

## Behavioral fixes from the issue tracker

- Unread badges are now seeded from the shared DB on startup, so they survive a restart instead of resetting to zero.
- Drafts persist. Room and DM drafts are written to the shared `draft_message` columns and restore after a restart; drafts typed in the official client load in Outpost too.
- Room mute syncs both ways over cmd86, including the shared DB notification flag. Clicking a room message's Seen by label requests the last-seen reader list (cmd126) and fills it in.
- Acknowledgement is now the official two-step flow: the first click sends `<acknowledge/>` and marks the message as requested, the second click sends `<acknowledged/>` with `sack="1"`.
- Minor wire parity: room names, cmd113 display names, and vCard fields are no longer trimmed; invite `dname` moved to the message attribute and only appears for offline/mobile targets; received filenames prefer the SI File.Name with colons stripped; file descriptions are stored verbatim.

Everything else is unchanged from v0.13.9.
