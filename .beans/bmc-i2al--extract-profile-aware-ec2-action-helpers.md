---
# bmc-i2al
title: Extract profile-aware EC2 action helpers
status: completed
openspec-link: openspec/changes/archive/2026-12-15-ec2find-action-menu/proposal.md
type: task
priority: normal
tags:
    - ec2find
    - refactor
created_at: 2026-12-15T17:02:51Z
updated_at: 2026-12-15T17:08:16Z
parent: bmc-4ofx
---

Refactor the existing EC2 action logic so it can be called for an explicit profile/instance instead of only via `ensureAWSProfile()`:

- `ec2connect`: extract a profile-parameterized flow (state check, auto-start handling based on config, ssm/ssh choice, SSH user selection, `connectSSH`/`connectSSM` via `syscall.Exec`). Existing `bmc ec2connect` keeps its current behavior/flags.
- `ec2stopstart`: extract reusable stop/start functions taking explicit profile, instance ID and instance metadata (for hibernate support) so both `bmc ec2stopstart` and `ec2find` can use them.
- Add a helper to run `runMFACheck` for a named profile.
- Keep `--json` and existing CLI behavior unchanged.
