# equinix access v1-policy-mask

Manage v1-policy-mask resources

Commands for managing v1-policy-mask resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-policy-mask](#create-policy-mask) | Create Policy Mask |
| [delete-policy-mask](#delete-policy-mask) | Delete Policy Mask |
| [disable-policy-mask](#disable-policy-mask) | Disable Policy Mask |
| [enable-policy-mask](#enable-policy-mask) | Enable Policy Mask |
| [get-policy-mask](#get-policy-mask) | Get Policy Mask |
| [list-policy-masks](#list-policy-masks) | List Policy Masks |
| [update-policy-mask](#update-policy-mask) | Update Policy Mask |

## create-policy-mask

Create Policy Mask

Allows a project admin to create a project-scoped policy mask. The mask controls which managed policies and managed permission sets are available within this project. Access is controlled by the project. The auth token's access policy must allow `action:use/createPolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask create-policy-mask [flags]
```

**Options**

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
      --project-id string                                                                                        Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                                                                           JSON payload for additional optional fields not exposed as flags
```

## delete-policy-mask

Delete Policy Mask

Allows a user to delete a project-scoped policy mask. The mask must be disabled first. Access is controlled by the mask. The auth token's access policy must allow `action:use/deletePolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask delete-policy-mask [flags]
```

**Options**

```
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --policy-mask-id-string string                                policy-mask-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## disable-policy-mask

Disable Policy Mask

Allows a user to disable a project-scoped policy mask. A disabled mask is treated as absent during policy mask resolution. Access is controlled by the mask. The auth token's access policy must allow `action:use/disablePolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask disable-policy-mask [flags]
```

**Options**

```
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --policy-mask-id-string string                                policy-mask-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## enable-policy-mask

Enable Policy Mask

Allows a user to re-enable a disabled project-scoped policy mask. Access is controlled by the mask. The auth token's access policy must allow `action:use/enablePolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask enable-policy-mask [flags]
```

**Options**

```
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --policy-mask-id-string string                                policy-mask-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## get-policy-mask

Get Policy Mask

Allows a user to retrieve a project-scoped policy mask. Access is controlled by the mask. The auth token's access policy must allow `action:use/getPolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask get-policy-mask [flags]
```

**Options**

```
      --policy-mask-id-string string                                policy-mask-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for request body fields
```

## list-policy-masks

List Policy Masks

Allows a user to list project-scoped policy masks with pagination. Authorization is checked against the project. The auth token's access policy must allow `action:use/listPolicyMasks`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask list-policy-masks [flags]
```

**Options**

```
      --page-size int       page-size field
      --page-token string   page-token field
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for additional optional fields not exposed as flags
```

## update-policy-mask

Update Policy Mask

Allows a user to update a project-scoped policy mask. Access is controlled by the mask. The auth token's access policy must allow `action:use/updatePolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask update-policy-mask [flags]
```

**Options**

```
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
