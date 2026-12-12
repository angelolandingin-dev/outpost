> Prerelease. Stable remains v0.13.8.

## Dual-session file fixes

- Outpost no longer competes with a same-account official client for incoming file transfers. Offers echoed from your own other session are skipped instead of auto-downloaded, and when the official client wins the download race, Outpost reuses the file it already placed in the shared Received Files folder instead of stalling until timeout.
- Outgoing files are now copied into the shared Received Files folder before sending, and the shared DB row's file_path is patched when the official client saves its own copy with a null path. Images sent from Outpost now preview correctly in the official client after restart (history reload) and in Outpost after restart. The live bubble in the official client still renders as a file chip at send time; its preview table is in-process memory that no other client can seed.
- Inline images render from cache synchronously with reserved dimensions, so switching chats or sending a message no longer flashes broken-image icons while images reload.
- File captions containing `>` no longer display as `&gt;`.

Everything else is unchanged from v0.13.9-beta.7.
