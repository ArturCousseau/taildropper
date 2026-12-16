# taildropper

A drop window for Taildrop on macOS and Linux. Go with Wails, talking to the
local `tailscaled`. [README.md](README.md) is the spec: read it before
changing behavior.

## Rules

- Everything in the repository is written in English: code, identifiers,
  comments, commit messages, branch names, PR and issue text, README and
  docs. (Chat with the user follows the user's language.)
- Conventional Commits: `feat:`, `fix:`, `docs:`, `chore:`, `refactor:`,
  `test:`, `ci:`, `build:`, `style:`, `perf:`. Optional scope, e.g.
  `feat(drop): paste images`. Imperative, lowercase, no trailing period.
- Branches use the same types: `feat/<short-slug>`, `fix/<short-slug>`,
  `docs/<short-slug>`, `chore/<short-slug>`… Never commit features straight
  to `main`; merge through a pull request.
- Use the local `tailscaled` via `tailscale.com/client/local`. Never use
  `tsnet`, never store auth keys or tokens.
- Only send to the user's own, online devices.
- Don't take over receiving on macOS: the Tailscale app owns it.
- The repository is public: never commit personal data (emails, tailnet
  IPs or names, device names, home paths). Tests use made-up names.

## Machines

The same code runs on both of the user's machines:

- Mac Mini: macOS, AeroSpace.
- Notebook: CachyOS + Nagi (Hyprland, Wayland), SSH alias `DCOS-nagi`.

Test file drop and clipboard on both: they behave differently on Wayland.

## Look

Match the Tailscale macOS app. Reference screenshots are in
`design/reference/` (gitignored: they show the account email and tailnet IPs,
so they stay local and never get committed or published).

- Dark gray window (about `#1e1e1e`), sidebar a bit darker, hairline
  dividers between columns.
- Device rows: name on the first line, Tailscale IP below in a smaller gray
  text, a status dot on the left (green online, gray offline), an OS icon
  after the name. Group headers in bold gray ("Pinned Devices" with a pin
  icon, then the owner's name).
- Selection: solid blue row (about `#2456d6`) with white text and rounded
  corners.
- Search field: darker than the background, rounded, magnifier icon.
- Drop zone: rounded rectangle with a dashed gray border, centered icon,
  gray two-line hint and a "Select a File…" button.
- Secondary buttons: rounded, gray fill, no border.
- Accent: the Tailscale red-pink (toggles and checkboxes, about `#f2525a`).
- System font (SF Pro on macOS), section titles bold and large.

The colors are approximate, read by eye from the screenshots.
