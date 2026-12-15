## Why

Bean: [.beans/bmc-lua8--activate-selected-ec2find-profile-before-action.md](../../../.beans/bmc-lua8--activate-selected-ec2find-profile-before-action.md)

`ec2find` acts on an instance belonging to a profile shown in the results, but choosing an action only ran the MFA check for that profile. It did not activate the profile internally the way `bmc profsel -p <profile>` does (including setting `AWS_PROFILE`), so connection commands that rely on the environment (such as `aws ssm start-session`) could use the wrong profile.

## What Changes

- When an action is chosen in `ec2find`, internally activate the selected instance's profile using the `profsel -p` flow: look up the profile, run its MFA check, and set `AWS_PROFILE` in the process environment before executing the action.
- Unknown-profile errors keep the same clear error message.

## Capabilities

### Modified Capabilities
- `ec2find-actions`: The action preparation requirement now also requires activating the selected profile internally (same flow as `bmc profsel -p`) before executing the action.

## Impact

- `cmd/profilehelper.go` — add profile activation helper.
- `cmd/ec2find.go` — use it before Connect/Stop/start actions.
- `cmd/ec2find_test.go` — update/add tests.
