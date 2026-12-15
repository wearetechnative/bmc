## Why

Bean: [.beans/bmc-4ofx--ec2find-action-menu.md](../../../.beans/bmc-4ofx--ec2find-action-menu.md)

`bmc ec2find` lists matching EC2 instances across all profiles in a group but is display-only; after finding a host the user must copy its ID and run a separate command (`ec2connect` or `ec2stopstart`) against the right profile. Adding an action menu to the search results makes the command directly actionable for the selected host.

## What Changes

- In interactive (non-JSON) mode, `ec2find` shows the matching instances in a selectable table instead of a static table.
- After selecting an instance, an action menu is shown:
  - **Connect** — follows the `ec2connect` flow (state check and optional auto-start, `ssm`/`ssh` choice, SSH user selection) using the selected instance's own profile.
  - **Stop/start** — follows the `ec2stopstart` flow (start when stopped, stop/hibernate menu when running) using the selected instance's own profile.
- Before executing an action, the MFA check is run for the selected instance's profile.
- After a stop/start action, the instance list is refreshed and the user can perform further actions.
- Connect replaces the `bmc` process via `syscall.Exec` and therefore ends `bmc` when the session ends.
- `--json` output remains unchanged.

## Capabilities

### New Capabilities
- `ec2find-actions`: Defines the selectable search results and the connect and stop/start action menu for `bmc ec2find`, including per-instance profile handling, MFA validation, list refresh, and unchanged JSON output.

### Modified Capabilities

## Impact

- **Affected code**:
  - `cmd/ec2find.go` — replace static table output with selectable table and action loop for interactive mode.
  - `cmd/ec2connect.go` — extract a profile-parameterized connect flow reusable from `ec2find` without changing the existing `ec2connect` CLI.
  - `cmd/ec2stopstart.go` — extract reusable stop/start helpers taking an explicit profile.
  - `cmd/profilehelper.go` — add a helper to run the MFA check for a named profile.
  - `cmd/ec2.go` — reuse the shared helpers where applicable without changing its behavior.
- **Dependencies**: none.
- **Docs**: update user documentation and `CHANGELOG.md` for the new `ec2find` actions.
