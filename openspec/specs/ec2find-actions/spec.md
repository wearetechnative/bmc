# ec2find-actions Specification

## Purpose
Defines the interactive action workflow for `bmc ec2find`, allowing users to select a matching EC2 instance and connect to it or change its power state directly from the search results.

## Requirements

### Requirement: Interactive selectable search results
In non-JSON mode, `bmc ec2find` SHALL present the matching instances in an interactive selectable table, including a Profile column when not already configured, instead of a static table.

#### Scenario: User selects a matching instance
- **WHEN** the user runs `bmc ec2find <search>` in a terminal and one or more instances match
- **THEN** the system SHALL show the matching instances as a selectable table
- **AND** the user SHALL be able to select one instance to act on

#### Scenario: User cancels selection
- **WHEN** the user cancels the instance table
- **THEN** the system SHALL exit without performing any action

#### Scenario: No matches
- **WHEN** no instances match the search string
- **THEN** the system SHALL report that no instances were found and exit as before

### Requirement: Action menu for selected instance
After an instance is selected, the system SHALL show an action menu with Connect and Stop/start options for that instance.

#### Scenario: Action menu is shown
- **WHEN** the user selects an instance from the `ec2find` results
- **THEN** the system SHALL display a menu offering Connect and Stop/start
- **AND** the menu SHALL allow the user to exit without acting

### Requirement: Connect uses ec2connect flow with selected profile
Selecting Connect SHALL run the same connection flow as `bmc ec2connect` (instance state check, stopped-instance auto-start behavior, `ssm`/`ssh` choice, SSH user selection) against the selected instance's profile rather than prompting for a profile.

#### Scenario: Connect a running instance
- **WHEN** the user selects Connect for a running instance
- **THEN** the system SHALL use the same connection method selection and connection behavior as `bmc ec2connect` for that instance and its profile

#### Scenario: Connect a stopped instance
- **WHEN** the user selects Connect for a stopped instance
- **THEN** the system SHALL apply the configured auto-start behavior from `bmc ec2connect`
- **AND** the system SHALL NOT prompt for an AWS profile

#### Scenario: Connect ends the process
- **WHEN** the connection is started via SSH or SSM
- **THEN** the system SHALL replace the `bmc` process with the connection command as `bmc ec2connect` does

### Requirement: Stop/start uses ec2stopstart flow with selected profile
Selecting Stop/start SHALL determine the current instance state and apply the same behavior as `bmc ec2stopstart`: start a stopped instance, or offer the stop/hibernate choices for a running instance, using the selected instance's profile rather than prompting for a profile.

#### Scenario: Stop/start a stopped instance
- **WHEN** the user selects Stop/start for a stopped instance
- **THEN** the system SHALL start the instance and wait for it to reach the running state, using the instance's profile

#### Scenario: Stop/start a running instance
- **WHEN** the user selects Stop/start for a running instance
- **THEN** the system SHALL show the stop options matching `bmc ec2stopstart`, including hibernate when supported
- **AND** the chosen stop or hibernate action SHALL be executed using the instance's profile

#### Scenario: Instance not in a startable/stoppable state
- **WHEN** the instance is neither running nor stopped
- **THEN** the system SHALL report the current state and perform no start or stop action

### Requirement: MFA check before action
Before executing an action on the selected instance, the system SHALL activate the selected instance's profile using the same flow as `bmc profsel -p <profile>`: verify the profile exists, run the MFA check for that profile, and set `AWS_PROFILE` to it for the action.

#### Scenario: MFA required for action
- **WHEN** the user selects an action for an instance whose profile requires MFA renewal
- **THEN** the system SHALL perform the MFA flow for that profile before executing the action

#### Scenario: Selected profile set for action
- **WHEN** the user chooses Connect or Stop/start for an instance
- **THEN** the system SHALL internally set `AWS_PROFILE` to the instance's profile before executing the action
- **AND** the profile SHALL be validated and MFA-checked as with `bmc profsel -p <profile>`

#### Scenario: Unknown profile
- **WHEN** the instance's profile cannot be found
- **THEN** the system SHALL report that the profile was not found and SHALL NOT execute the action

### Requirement: Multiple actions after stop/start
After a stop/start action completes, the system SHALL refresh the instance list for the selected group's profiles and return to the selection/action flow so multiple actions can be performed.

#### Scenario: Returning to refreshed list after stop/start
- **WHEN** a stop/start action finishes for an instance
- **THEN** the system SHALL reload the instances for the selected group's profiles
- **AND** the user SHALL be able to select an instance and perform another action
- **AND** the refreshed list SHALL reflect the changed state

### Requirement: JSON output unchanged
The `--json` flag SHALL continue to output the matching instances as a JSON array and SHALL NOT show any interactive selection or action menu.

#### Scenario: JSON output
- **WHEN** the user runs `bmc ec2find <search> --json`
- **THEN** the system SHALL print the JSON array of matching instances and exit without prompting
