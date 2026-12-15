## Context

`runMFACheckForProfile` validated MFA but did not set `AWS_PROFILE` or otherwise mirror the `bmc profsel -p <profile>` activation flow. Actions like SSM connect shell out via `syscall.Exec` with `os.Environ()`, so the environment profile matters.

## Decisions

Add `activateProfileForAction(name string) error` in `cmd/profilehelper.go`:
1. Load profiles and find `name` (error `profile %q not found` if missing).
2. Run `runMFACheck(p)`.
3. `os.Setenv("AWS_PROFILE", name)`.

Use it in `runEC2FindActions` before Connect and Stop/start instead of `runMFACheckForProfile`. Keep `runMFACheckForProfile` as the MFA-only helper or remove if unused; tests cover activation error and env behavior where feasible.

## Risks

- Mutating process env is intended and only affects this short-lived process and its child (`syscall.Exec`).
