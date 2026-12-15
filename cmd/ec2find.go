package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wearetechnative/bmc/internal/awsconfig"
	"github.com/wearetechnative/bmc/internal/awsops"
	"github.com/wearetechnative/bmc/internal/config"
	"github.com/wearetechnative/bmc/internal/ui"
)

var ec2findJSON bool

var ec2findCmd = &cobra.Command{
	Use:   "ec2find <search-string>",
	Short: "Find EC2 instances across all profiles in a group",
	Args:  cobra.ExactArgs(1),
	RunE:  runEC2Find,
}

func init() {
	ec2findCmd.Flags().BoolVar(&ec2findJSON, "json", false, "Output instances as JSON array")
	rootCmd.AddCommand(ec2findCmd)
}

func runEC2Find(cmd *cobra.Command, args []string) error {
	searchString := strings.ToLower(args[0])
	if searchString == "" {
		return fmt.Errorf("search string cannot be empty")
	}

	profiles, err := awsconfig.LoadProfiles()
	if err != nil {
		return err
	}

	groups := awsconfig.Groups(profiles)
	if len(groups) == 0 {
		return fmt.Errorf("no profile groups found")
	}

	groupItems := make([]ui.Item, len(groups))
	for i, g := range groups {
		groupItems[i] = ui.Item{Title: g}
	}

	selectedGroup, err := ui.Choose("Select AWS account group to search in", groupItems)
	if err != nil {
		return err
	}
	if selectedGroup == "" {
		return nil
	}

	groupProfiles := awsconfig.ByGroup(profiles, selectedGroup)
	profileNames := make([]string, len(groupProfiles))
	for i, p := range groupProfiles {
		profileNames[i] = p.Name
	}

	fmt.Fprintf(os.Stderr, "Searching for %q across %d profiles...\n", args[0], len(profileNames))
	allInstances := awsops.ListInstancesForProfiles(profileNames)

	matches := filterInstances(allInstances, searchString)

	if len(matches) == 0 {
		fmt.Fprintf(os.Stderr, "No instances found matching %q in group %q\n", args[0], selectedGroup)
		if ec2findJSON {
			fmt.Println("[]")
		}
		return nil
	}

	if ec2findJSON {
		data, err := json.Marshal(matches)
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	cols := cfg.EC2.Columns
	hasProfile := false
	for _, c := range cols {
		if c == "Profile" {
			hasProfile = true
			break
		}
	}
	if !hasProfile {
		cols = append(cols, "Profile")
	}

	return runEC2FindActions(matches, cols, args[0], searchString, profileNames)
}

// filterInstances returns instances matching searchString case-insensitively
// on ID, name, IPs and profile.
func filterInstances(instances []awsops.Instance, searchString string) []awsops.Instance {
	query := strings.ToLower(searchString)
	var matches []awsops.Instance
	for _, inst := range instances {
		combined := strings.ToLower(inst.InstanceID + inst.Name + inst.PrivateIP + inst.PublicIP + inst.Profile)
		if strings.Contains(combined, query) {
			matches = append(matches, inst)
		}
	}
	return matches
}

// findInstanceByID returns the instance with the given ID from instances.
func findInstanceByID(instances []awsops.Instance, instanceID string) (awsops.Instance, bool) {
	for _, inst := range instances {
		if inst.InstanceID == instanceID {
			return inst, true
		}
	}
	return awsops.Instance{}, false
}

// runEC2FindActions lets the user select a matching instance and perform
// actions on it, returning to a refreshed list after stop/start.
func runEC2FindActions(matches []awsops.Instance, cols []string, searchArg, searchString string, profileNames []string) error {
	for {
		if len(matches) == 0 {
			fmt.Fprintf(os.Stderr, "No instances found matching %q\n", searchArg)
			return nil
		}

		instanceID, err := selectInstanceID(matches, cols)
		if err != nil {
			return err
		}
		if instanceID == "" {
			return nil
		}

		inst, ok := findInstanceByID(matches, instanceID)
		if !ok {
			continue
		}

		action, err := ui.Choose(fmt.Sprintf("Action for %s", instanceID), []ui.Item{
			{Title: "Connect"},
			{Title: "Stop/start"},
			{Title: "Exit"},
		})
		if err != nil {
			if errors.Is(err, ui.ErrBack) {
				continue
			}
			return err
		}

		switch action {
		case "", "Exit":
			return nil
		case "Connect":
			if err := activateProfileForAction(inst.Profile); err != nil {
				return err
			}
			return connectInstanceWithProfile(inst.Profile, instanceID, "", "")
		case "Stop/start":
			if err := activateProfileForAction(inst.Profile); err != nil {
				return err
			}
			if err := stopStartInstance(inst.Profile, instanceID, matches); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "Refreshing instances...\n")
			matches = filterInstances(awsops.ListInstancesForProfiles(profileNames), searchString)
		}
	}
}
