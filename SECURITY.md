# Security

Report privately through GitHub's private vulnerability reporting, or to the owner directly.

There are no accounts: the service listens on loopback and `tailscale serve` is the way in. It
refuses unknown `Host` names and state-changing requests from another origin, and nothing may frame
it unless an origin is listed in `SAFFRON_FRAME_ORIGINS`.
