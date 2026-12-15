package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wearetechnative/bmc/internal/awsops"
)

func TestFilterInstances(t *testing.T) {
	instances := []awsops.Instance{
		{InstanceID: "i-111", Name: "web-01", PrivateIP: "10.0.1.10", PublicIP: "203.0.113.1", Profile: "prod-eu"},
		{InstanceID: "i-222", Name: "db-01", PrivateIP: "10.0.2.20", PublicIP: "", Profile: "prod-us"},
	}

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"matches id", "I-111", []string{"i-111"}},
		{"matches name case-insensitively", "WEB", []string{"i-111"}},
		{"matches private ip", "10.0.2", []string{"i-222"}},
		{"matches public ip", "203.0.113", []string{"i-111"}},
		{"matches profile", "prod-us", []string{"i-222"}},
		{"matches multiple", "prod", []string{"i-111", "i-222"}},
		{"no match", "nope", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterInstances(instances, tt.query)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d matches, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i].InstanceID != tt.want[i] {
					t.Errorf("match %d = %q, want %q", i, got[i].InstanceID, tt.want[i])
				}
			}
		})
	}
}

func TestFindInstanceByID(t *testing.T) {
	instances := []awsops.Instance{
		{InstanceID: "i-111", Profile: "prod-eu"},
		{InstanceID: "i-222", Profile: "prod-us"},
	}

	got, ok := findInstanceByID(instances, "i-222")
	if !ok {
		t.Fatal("expected instance to be found")
	}
	if got.Profile != "prod-us" {
		t.Errorf("profile = %q, want prod-us", got.Profile)
	}

	if _, ok := findInstanceByID(instances, "i-999"); ok {
		t.Error("expected i-999 not to be found")
	}
}

func TestConnectMethodFor(t *testing.T) {
	tests := []struct {
		name string
		user string
		key  string
		want string
	}{
		{"no flags prompts", "", "", ""},
		{"user forces ssh", "ubuntu", "", "ssh"},
		{"key forces ssh", "", "~/.ssh/id", "ssh"},
		{"both force ssh", "ubuntu", "~/.ssh/id", "ssh"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := connectMethodFor(tt.user, tt.key); got != tt.want {
				t.Errorf("connectMethodFor(%q, %q) = %q, want %q", tt.user, tt.key, got, tt.want)
			}
		})
	}
}

func TestActivateProfileForAction(t *testing.T) {
	home := t.TempDir()
	awsDir := filepath.Join(home, ".aws")
	if err := os.MkdirAll(awsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	config := "[profile base]\nregion = eu-west-1\n\n[profile target]\nregion = eu-west-1\nsource_profile = base\n"
	if err := os.WriteFile(filepath.Join(awsDir, "config"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("AWS_PROFILE", "")

	if err := activateProfileForAction("target"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := os.Getenv("AWS_PROFILE"); got != "target" {
		t.Errorf("AWS_PROFILE = %q, want target", got)
	}

	if err := activateProfileForAction("unknown"); err == nil {
		t.Fatal("expected error for unknown profile")
	}
}

func TestRunMFACheckForProfileUnknownProfile(t *testing.T) {
	home := t.TempDir()
	awsDir := filepath.Join(home, ".aws")
	if err := os.MkdirAll(awsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	config := "[profile known]\nregion = eu-west-1\n"
	if err := os.WriteFile(filepath.Join(awsDir, "config"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)

	err := runMFACheckForProfile("unknown")
	if err == nil {
		t.Fatal("expected error for unknown profile")
	}
	if !strings.Contains(err.Error(), `profile "unknown" not found`) {
		t.Errorf("unexpected error: %v", err)
	}
}
