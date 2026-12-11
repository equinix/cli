## equinix access v1-policy-mask disable-policy-mask

Disable Policy Mask

### Synopsis

Allows a user to disable a project-scoped policy mask. A disabled mask is treated as absent during policy mask resolution. Access is controlled by the mask. The auth token's access policy must allow `action:use/disablePolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask disable-policy-mask [flags]
```

### Options

```
  -h, --help[=true|false]                                           help for disable-policy-mask
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --policy-mask-id-string string                                policy-mask-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-policy-mask](equinix_access_v1-policy-mask.md)	 - Manage v1-policy-mask resources

