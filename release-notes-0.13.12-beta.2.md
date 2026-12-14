> Prerelease. Stable remains v0.13.11.

## Fix

- Replaced the native browser `title` tooltip on reaction chips with a themed hover popover showing the emoji, reaction count, reactor names (with a `You` badge on your own reaction), formatted local timestamps, and click action hint.
- Fixed live incoming reaction timestamps using UTC (`toISOString`) instead of local time.
- Deduplicated per-user entries inside reaction groups and closed the popover on timeline re-render/scroll/click so counts and tooltips cannot go stale.

Includes the Discord-style code block highlighting from v0.13.12-beta.1. Everything else is unchanged from v0.13.11.
