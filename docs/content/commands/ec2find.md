---
title: "ec2find"
weight: 33
description: "Find EC2 instances across all profiles in an account group"
---

`bmc ec2find` searches for EC2 instances across all AWS profiles in an account group simultaneously.

## Usage

```bash
bmc ec2find nginx            # Search across profiles (select group interactively)
bmc ec2find nginx --json     # Same search, output as JSON array
```

## How it works

1. You select an AWS account group from an interactive picker
2. BMC queries all profiles in that group in parallel
3. Results matching your search string are shown
4. You select an instance and choose an action:
   - **Connect** — same flow as `bmc ec2connect` (state check, auto-start, SSM/SSH choice) using the instance's profile
   - **Stop/start** — same flow as `bmc ec2stopstart` using the instance's profile
   - **Exit** — leave without acting

Before an action, the selected instance's profile is activated internally with the same flow as `bmc profsel -p <profile>`: the profile is looked up, the MFA check is run, and `AWS_PROFILE` is set for the action. After stop/start the instance list is refreshed so you can perform further actions. Connect replaces the `bmc` process with the SSH or SSM session, so `bmc` exits when that session ends.

The search is a case-insensitive substring match on: instance ID, name, private IP, public IP, and profile name.

## JSON output

`--json` outputs matching instances as a JSON array. Group selection remains interactive via the terminal, so piping still works:

```bash
bmc ec2find nginx --json | jq '.[].InstanceId'
```

The JSON always includes the `Profile` field identifying which AWS profile each instance belongs to:

```json
[
  {
    "InstanceId": "i-0abc123",
    "Name": "nginx-prod-01",
    "PrivateIpAddress": "10.0.1.5",
    "PublicIpAddress": "3.75.10.20",
    "State": "running",
    "Hibernate": "no",
    "Scheduler": "yes",
    "Profile": "technative-prod"
  }
]
```
