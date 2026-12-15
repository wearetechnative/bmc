---
# bmc-lua8
title: Activate selected ec2find profile before action
status: completed
openspec-link: openspec/changes/archive/2026-12-15-ec2find-set-active-profile/proposal.md
type: task
priority: normal
created_at: 2026-12-15T21:06:46Z
updated_at: 2026-12-15T21:07:27Z
---

When an action is chosen in ec2find for an instance, internally activate the instance's profile with the same flow as bmc profsel -p <profile> (profile lookup, MFA check, set AWS_PROFILE for the action, e.g. aws ssm).
