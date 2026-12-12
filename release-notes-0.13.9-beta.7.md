> Prerelease. Stable remains v0.13.8.

## Pin body now survives the server

- Pin stanzas (room cmd142, DM cmd151) now escape body text the way the official packet writer does: only `&`, `<`, `>` are escaped, quotes stay literal. Outpost previously escaped every JSON quote to `&#34;`, which corrupted the pin payload after server relay, so pins made in Outpost never appeared in the official client (live or after restart).
- Added a `PINTX` trace line (cmd, destination, payload) to file_rx.log for pin diagnosis.

Everything else is unchanged from v0.13.9-beta.6.
