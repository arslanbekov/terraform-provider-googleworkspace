Hi there,

Thank you for opening an issue. Please keep this tracker for bug reports and feature requests for the `arslanbekov/googleworkspace` provider.

### Terraform Version
Run `terraform -v` to show the version. If you are not running the latest version of Terraform, please upgrade because your issue may have already been fixed.

### Affected Resource(s)
Please list the resources as a list, for example:
- googleworkspace_user
- googleworkspace_group_member

If this issue appears to affect multiple resources, it may be an issue with Terraform's core, so please mention this.

### Terraform Configuration Files
```hcl
# Copy-paste your Terraform configurations here - for large Terraform configs,
# please use a service like Dropbox and share a link to the ZIP file. For
# security, you can also encrypt the files using our GPG public key.
```

### Debug Output
Please provide a link to a GitHub Gist containing the complete debug output: https://developer.hashicorp.com/terraform/internals/debugging. Please do NOT paste the debug output in the issue; just paste a link to the Gist. Check it for secrets (tokens, keys) first.

### Panic Output
If Terraform produced a panic, please provide a link to a GitHub Gist containing the output of the `crash.log`.

### Expected Behavior
What should have happened?

### Actual Behavior
What actually happened?

### Steps to Reproduce
Please list the steps required to reproduce the issue, for example:
1. `terraform apply`

### Important Factoids
Is there anything atypical about your setup that we should know? For example: authentication method (domain-wide delegation, admin roles on the service account, access token), custom admin roles, or secondary domains.

### References
Are there any other GitHub issues (open or closed) or Pull Requests that should be linked here? For example:
- GH-1234
