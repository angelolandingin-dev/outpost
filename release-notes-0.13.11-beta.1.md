> Prerelease. Stable remains v0.13.10.

## Fix

- Required-acknowledgement display repaired on the receiver side. Messages sent with ack-required checked now flag correctly in Outpost from the `ack` attribute on the stanza, and a sender's right-click "Request Acknowledgement" on an older message flags it live and persists `is_acknowledgement` to the shared DB. Self-acknowledge sending is unchanged.

Everything else is unchanged from v0.13.10.
