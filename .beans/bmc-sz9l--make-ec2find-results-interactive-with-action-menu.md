---
# bmc-sz9l
title: Make ec2find results interactive with action menu
status: completed
openspec-link: openspec/changes/archive/2026-12-15-ec2find-action-menu/proposal.md
type: task
priority: normal
tags:
    - ec2find
    - tui
created_at: 2026-12-15T17:02:51Z
updated_at: 2026-12-15T17:08:16Z
parent: bmc-4ofx
---

In `bmc ec2find` (non-JSON mode):

- Replace the static results table with an interactive selectable table (reuse `selectInstanceID` / `ui.SelectFromTable`) so the user selects an instance.
- Resolve the full `awsops.Instance` for the selection including its `Profile`.
- Show an action menu for the selected instance:
  - Connect (same flow as `ec2connect`).
  - Stop/start (same flow as `ec2stopstart`).
  - Exit/back.
- Run `runMFACheck` for the selected instance's profile before the action.
- After stop/start, refresh the instance list across the selected group's profiles and return to selection/action so multiple actions can be performed.
- Connect replaces the process via `syscall.Exec`, ending bmc after the session.
- `--json` output remains unchanged.
