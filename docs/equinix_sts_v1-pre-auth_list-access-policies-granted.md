## equinix sts v1-pre-auth list-access-policies-granted

List Access Policies Granted

### Synopsis

Lists the access policies granted to the subject identified by the given token within a project.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-pre-auth list-access-policies-granted [flags]
```

### Options

```
  -h, --help[=true|false]                                       help for list-access-policies-granted
      --list-policies-granted-input-page-size int               When paging through results, this is an integer indicating the maximum number of results to return. Note, it is   possible for fewer results to be returned even when the end of the result set has not been reached.
      --list-policies-granted-input-page-token string           When paging through results, the PageToken is an opaque indicator that identifies a page.
      --list-policies-granted-input-project-id string           Globally unique identifier of a project.
      --list-policies-granted-input-subject-token string        An ID or access token indicating the subject to list granted access policies for
      --list-policies-granted-input-subject-token-type string   list-policies-granted-input-subject-token-type
      --request string                                          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix sts v1-pre-auth](equinix_sts_v1-pre-auth.md)	 - Manage v1-pre-auth resources

