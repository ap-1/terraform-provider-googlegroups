# Google Groups Provider

OpenTofu provider for reading and changing Google Groups settings as a group manager, through the Groups web app's internal API

Intended for managed Workspace domains, such as universities, where the managing account has only the group manager role or cannot use the [Groups Settings API](https://developers.google.com/workspace/admin/groups-settings/concepts) through Google Cloud.

```hcl
provider "googlegroups" {
  exec {
    command = "google-session"
    args    = ["groups-svc@example.edu"]
  }
}

resource "googlegroups_settings" "team" {
  group          = "team@example.edu"
  who_can_post   = "anyone"
  subject_prefix = "[team]"
}
```
