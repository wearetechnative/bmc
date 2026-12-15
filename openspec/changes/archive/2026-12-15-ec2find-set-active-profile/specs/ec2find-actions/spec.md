# Spec Delta

## MODIFIED Requirements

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
