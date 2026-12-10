## equinix access v1-policy-mask update-policy-mask

Update Policy Mask

### Synopsis

Allows a user to update a project-scoped policy mask. Access is controlled by the mask. The auth token's access policy must allow `action:use/updatePolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask update-policy-mask [flags]
```

### Options

```
  -h, --help[=true|false]                                                                                        help for update-policy-mask
      --policy-mask-id-string string                                                                             policy-mask-id-string
      --project-id-list-grants-project-id-parameter-one-of string                                                project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                                                 project-id-string
      --request string                                                                                           JSON payload for additional optional fields not exposed as flags
      --update-policy-mask-body-additional-properties string                                                     update-policy-mask-body-additional-properties (JSON)
      --update-policy-mask-body-description string                                                               update-policy-mask-body-description
      --update-policy-mask-body-last-rev string                                                                  An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --update-policy-mask-body-managed-permission-sets-array-of-string string                                   update-policy-mask-body-managed-permission-sets-array-of-string (JSON array)
      --update-policy-mask-body-managed-permission-sets-create-policy-mask-body-managed-policies-one-of string   update-policy-mask-body-managed-permission-sets-create-policy-mask-body-managed-policies-one-of
      --update-policy-mask-body-managed-policies-array-of-string string                                          update-policy-mask-body-managed-policies-array-of-string (JSON array)
      --update-policy-mask-body-managed-policies-create-policy-mask-body-managed-policies-one-of string          update-policy-mask-body-managed-policies-create-policy-mask-body-managed-policies-one-of
      --update-policy-mask-body-subtract-additional-properties string                                            update-policy-mask-body-subtract-additional-properties (JSON)
      --update-policy-mask-body-subtract-managed-permission-sets string                                          update-policy-mask-body-subtract-managed-permission-sets (JSON array)
      --update-policy-mask-body-subtract-managed-policies string                                                 update-policy-mask-body-subtract-managed-policies (JSON array)
      --update-policy-mask-body-tags string                                                                      Additional user-controlled data about this resource. (JSON)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-policy-mask](equinix_access_v1-policy-mask.md)	 - Manage v1-policy-mask resources

