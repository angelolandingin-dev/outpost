## Outpost 0.13.9

- Full parity fixes from the audit: message, reaction, pin, star, edit, typing, receipt, and read-state stanzas now match the official client on the wire and in the shared database.
- Messages, reactions, and file images sent from Outpost now appear live in the official client when both run on the same machine.
- Pins sent from Outpost now reach the official client.
- @mentions highlight in groups and support multi-word names.
- Images no longer flash broken while loading, and file captions render correctly.
- Group photos, the Edit Group dialog, and empty groups persisting across restarts all work as before.

Known limits unchanged: group "Seen by" lists (the server does not relay room read receipts), calls, and Drive are not supported.
