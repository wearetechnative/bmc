## 1. Extract profile-aware action helpers

- [x] 1.1 Add `runMFACheckForProfile(name string) error` in `cmd/profilehelper.go` (load profiles, find by name, `runMFACheck`)
- [x] 1.2 Extract `connectInstanceWithProfile(profile, instanceID, user, key string) error` from `runEC2Connect` in `cmd/ec2connect.go`; make `connectSSH(instanceID, user, key string)` explicit and update `cmd/ec2.go`
- [x] 1.3 Extract `stopStartInstance(profile, instanceID string, instances []awsops.Instance) error` in `cmd/ec2stopstart.go` and use it from `runEC2StopStart`
- [x] 1.4 Add pure helpers `filterInstances`, `findInstanceByID`, `connectMethodFor` used by the flows above; verify `go build ./...`

## 2. Implement ec2find interactive actions

- [x] 2.1 In `cmd/ec2find.go`, replace static table output (non-JSON) with a loop using `selectInstanceID` over the current matches with `Profile` column included
- [x] 2.2 Add action menu (`Connect`, `Stop/start`, `Exit` handling; ESC returns to list) and run `runMFACheckForProfile` for the selected instance's profile before each action
- [x] 2.3 Implement Connect via `connectInstanceWithProfile` and Stop/start via `stopStartInstance`; after stop/start refresh matches via `awsops.ListInstancesForProfiles` + filter, returning to the list (exit if none match)
- [x] 2.4 Keep `--json` behavior and messages unchanged

## 3. Tests and verification

- [x] 3.1 Add unit tests for `filterInstances`, `findInstanceByID`, `connectMethodFor`, and `runMFACheckForProfile` unknown-profile handling
- [x] 3.2 Run `go test ./...`, `go vet ./...`, and `go build ./...`; fix any failures
- [x] 3.3 Verify `--json` output path is unchanged and interactive flow compiles/lints cleanly (manual TTY smoke test where possible)

## 4. Docs and changelog

- [x] 4.1 Update `docs/content/commands/ec2find.md` with the action menu and multi-action behavior
- [x] 4.2 Add a `## NEXT VERSION` entry in `CHANGELOG.md` under `### Added` describing ec2find actions
- [x] 4.3 Validate OpenSpec change, archive it, update bean statuses/summaries, and commit
