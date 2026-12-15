---
# bmc-4ofx
title: ec2find action menu
status: completed
openspec-link: openspec/changes/archive/2026-12-15-ec2find-action-menu/proposal.md
type: epic
priority: normal
tags:
    - ec2find
    - tui
created_at: 2026-12-15T17:02:45Z
updated_at: 2026-12-15T17:08:16Z
---

Add an action menu to `bmc ec2find` after the search results, so users can act directly on a selected EC2 instance across profiles within the selected group.

Decided design:
- Show search results as an interactive selectable table (like `ec2`/`ec2stopstart`) instead of a static table.
- Actions for the selected instance (using its own `inst.Profile`):
  - Connect: follows the `ec2connect` flow (state check / auto-start, ssm/ssh choice, SSH user choice).
  - Stop/start: follows the `ec2stopstart` flow (state-based start or stop/hibernate).
- Reuse existing action logic directly (no subprocess calls to `bmc` commands).
- Run `runMFACheck` for the selected instance's profile before executing the action.
- Connect uses `syscall.Exec` and therefore ends bmc after the session (no return to the menu).
- Stop/start returns to the action menu / refreshed instance list so multiple actions can be performed.
- `--json` output remains unchanged.

See child beans for breakdown.
