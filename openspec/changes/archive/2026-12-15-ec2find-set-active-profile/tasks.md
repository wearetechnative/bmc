## 1. Implement profile activation

- [x] 1.1 Add `activateProfileForAction(name string) error` in `cmd/profilehelper.go` (lookup profile, MFA check, `os.Setenv("AWS_PROFILE", name)`)
- [x] 1.2 Use it in `runEC2FindActions` in `cmd/ec2find.go` before Connect and Stop/start actions

## 2. Tests and verification

- [x] 2.1 Add/update unit tests for profile activation (unknown profile error, profiles lookup behavior)
- [x] 2.2 Run `gofmt`, `go build ./...`, `go vet ./...`, `go test ./...` and `nix flake check --no-build`
- [x] 2.3 Validate and archive OpenSpec change, update bean and commit
