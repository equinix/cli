## equinix access v1-policy-mask create-policy-mask

Create Policy Mask

### Synopsis

Allows a project admin to create a project-scoped policy mask. The mask controls which managed policies and managed permission sets are available within this project. Access is controlled by the project. The auth token's access policy must allow `action:use/createPolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask create-policy-mask [flags]
```

### Options

```
      --create-policy-mask-body-additional-properties string                                                     create-policy-mask-body-additional-properties (JSON)
      --create-policy-mask-body-description string                                                               create-policy-mask-body-description
      --create-policy-mask-body-managed-permission-sets-array-of-string string                                   create-policy-mask-body-managed-permission-sets-array-of-string (JSON array)
      --create-policy-mask-body-managed-permission-sets-create-policy-mask-body-managed-policies-one-of string   create-policy-mask-body-managed-permission-sets-create-policy-mask-body-managed-policies-one-of
      --create-policy-mask-body-managed-policies-array-of-string string                                          create-policy-mask-body-managed-policies-array-of-string (JSON array)
      --create-policy-mask-body-managed-policies-create-policy-mask-body-managed-policies-one-of string          create-policy-mask-body-managed-policies-create-policy-mask-body-managed-policies-one-of
      --create-policy-mask-body-policy-mask-id string                                                            Uniquely identifies a policy mask globally or within a governing project.
      --create-policy-mask-body-subtract-additional-properties string                                            create-policy-mask-body-subtract-additional-properties (JSON)
      --create-policy-mask-body-subtract-managed-permission-sets string                                          create-policy-mask-body-subtract-managed-permission-sets (JSON array)
      --create-policy-mask-body-subtract-managed-policies string                                                 create-policy-mask-body-subtract-managed-policies (JSON array)
      --create-policy-mask-body-tags string                                                                      Additional user-controlled data about this resource. (JSON)
  -h, --help[=true|false]                                                                                        help for create-policy-mask
      --project-id string                                                                                        Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                                                                           JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-policy-mask](equinix_access_v1-policy-mask.md)	 - Manage v1-policy-mask resources

