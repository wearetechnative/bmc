## Context

`bmc ec2find <search>` loads profile groups from `~/.aws/config`, asks the user to pick a group, lists instances for all profiles in that group concurrently, filters on instance fields plus profile name, and prints a static table (`ui.ShowTable`). The instance records already carry `Profile`.

Existing action logic lives in `cmd/ec2connect.go` and `cmd/ec2stopstart.go`, but both resolve the profile through `ensureAWSProfile()` (flags/env/interactive picker) and `ec2connect` reads SSH user/key from package-level command flags. `ec2find` spans multiple profiles, so actions must use the selected instance's `Profile` instead of prompting again.

## Goals / Non-Goals

**Goals:**
- Select an instance from the `ec2find` results and execute Connect or Stop/start directly.
- Reuse the existing `ec2connect` and `ec2stopstart` flows without duplicating logic or invoking subprocesses.
- Validate MFA for the selected instance's profile before acting.
- Return to a refreshed result list after stop/start so multiple actions can be performed.
- Keep `--json` and existing commands' behavior unchanged.

**Non-Goals:**
- Changing `ec2find` search semantics or profile-group selection.
- Adding a scheduler action to `ec2find`.
- Returning to the menu after Connect (it ends the process via `syscall.Exec`, as decided in the epic).
- Supporting non-interactive action selection.

## Decisions

### Decision: Split profile resolution from action flows
Extract profile-parameterized functions:
- `connectInstanceWithProfile(profile, instanceID, user, key string) error` in `cmd/ec2connect.go` containing state check, auto-start handling, connection method choice, and SSH/SSM dispatch. `runEC2Connect` keeps argument/flag/instance selection and calls it with `ec2connectUser`/`ec2connectKey`.
- `connectSSH(instanceID, user, key string)` takes the user explicitly so `ec2.go` (no user flag) and `ec2connect`/`ec2find` share one implementation.
- `stopStartInstance(profile, instanceID string, instances []awsops.Instance) error` in `cmd/ec2stopstart.go` containing the state lookup and start/stop dispatch. `runEC2StopStart` performs its existing profile/list/picker steps and calls it.
- `runMFACheckForProfile(name string) error` in `cmd/profilehelper.go` loads profiles, finds the named profile, and calls `runMFACheck`.

`ec2.go` keeps its own action menu and scheduler action; it only adapts to the `connectSSH` signature.

### Decision: Interactive loop in `ec2find`
For non-JSON mode:
1. Compute columns from `cfg.EC2.Columns` plus `Profile` (as today).
2. Loop: present `selectInstanceID` over current matches; on cancel return nil. Look up the full `awsops.Instance` by selected ID.
3. Show `ui.Choose` action menu with `Connect`, `Stop/start`, `Exit`. ESC at this menu returns to the instance list.
4. Run `runMFACheckForProfile(inst.Profile)` before dispatch.
5. `Connect` calls `connectInstanceWithProfile(inst.Profile, id, "", "")` and returns its result (process replaced by `syscall.Exec`).
6. `Stop/start` calls `stopStartInstance(inst.Profile, id, matches)`, then re-queries `awsops.ListInstancesForProfiles(profileNames)`, re-applies the existing search filter, reports if no matches remain (exit), and continues the loop.

### Decision: Testable pure helpers
Keep search filtering and instance lookup as small pure helpers (`filterInstances`, `findInstanceByID`) and test them. Connection method forcing (`connectMethodFor`) is also a pure helper tested for flag-driven SSH selection vs prompt. MFA helper tests cover unknown profile errors without touching AWS.

## Risks / Trade-offs

- `ListInstancesForProfiles` prints per-profile errors to stdout on query failure; existing behavior, unchanged.
- Connect ends the process; this is intentional per epic decision.
- Stop/start waits for state transition before refreshing; refresh only after completion gives accurate state.
- `runMFACheck` may prompt for MFA on the selected profile; expected.
