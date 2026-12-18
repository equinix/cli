# equinix networkedge acl-template

Manage acl-template resources

Commands for managing acl-template resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-device-acl-template](#create-device-acl-template) | Create ACL Template |
| [create-device-templatesby-uuid](#create-device-templatesby-uuid) | Add ACL to Virtual Device |
| [delete-device-acl-by-uuid](#delete-device-acl-by-uuid) | Delete ACL template By Uuid |
| [get-device-acl-template](#get-device-acl-template) | Get ACL Templates |
| [get-device-template-by-uuid](#get-device-template-by-uuid) | Get ACL Template By Uuid |
| [get-device-templates-by-uuid](#get-device-templates-by-uuid) | Get ACL of Virtual Device |
| [update-device-acl-template-by-uuid](#update-device-acl-template-by-uuid) | Update ACL Template By Uuid |
| [update-device-templatesby-uuid](#update-device-templatesby-uuid) | Update ACL of Virtual Device |

## create-device-acl-template

Create ACL Template

Creates ACL templates. You can find the unique ID of the ACL template in the location header.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template create-device-acl-template [flags]
```

**Options**

```
      --account-ucm-id string                               account-ucm-id field
      --acl-template-request-additional-properties string   acl-template-request-additional-properties (JSON)
      --acl-template-request-description string             The ACL template description.
      --acl-template-request-inbound-rules string           An array of inbound rules. (JSON array)
      --acl-template-request-name string                    The ACL template name.
      --acl-template-request-project-id string              Customer project Id. Check your projectId under Resource Management on Equinix Portal. You should have access to a project to see or create assets under it. Equinix will assign a projectId if you do not provide one.
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## create-device-templatesby-uuid

Add ACL to Virtual Device

Updates the details of ACL templates associated with a device. You must provide the unique ID of an existing virtual device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template create-device-templatesby-uuid [flags]
```

**Options**

```
      --account-ucm-id string                               account-ucm-id field
      --acl-template-request-acl-details string             An array of ACLs. (JSON array)
      --acl-template-request-additional-properties string   acl-template-request-additional-properties (JSON)
      --request string                                      JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string                          Unique Id of a virtual device. (required)
```

## delete-device-acl-by-uuid

Delete ACL template By Uuid

Deletes an ACL template. You must provide the unique Id of the ACL template as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template delete-device-acl-by-uuid [flags]
```

**Options**

```
      --account-ucm-id string   account-ucm-id field
      --request string          JSON payload for additional optional fields not exposed as flags
      --uuid string             Unique ID of an ACL template (required)
```

## get-device-acl-template

Get ACL Templates

Returns all ACL templates. The ACL templates list the networks that require access to the device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template get-device-acl-template [flags]
```

**Options**

```
      --account-ucm-id string   account-ucm-id field
      --limit int               limit field
      --offset int              offset field
      --project-ids string      project-ids field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## get-device-template-by-uuid

Get ACL Template By Uuid

Returns details of any existing template. You must provide the unique ID of an existing template as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template get-device-template-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Unique Id of an ACL template (required)
```

## get-device-templates-by-uuid

Get ACL of Virtual Device

Returns the details of ACL templates associated with a device. You must provide the unique ID of an existing virtual device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template get-device-templates-by-uuid [flags]
```

**Options**

```
      --request string               JSON payload for request body fields
      --virtual-device-uuid string   Unique Id of a virtual device. (required)
```

## update-device-acl-template-by-uuid

Update ACL Template By Uuid

Updates an ACL template. You must pass the unique Id of the ACL template as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template update-device-acl-template-by-uuid [flags]
```

**Options**

```
      --account-ucm-id string                               account-ucm-id field
      --acl-template-request-additional-properties string   acl-template-request-additional-properties (JSON)
      --acl-template-request-description string             The ACL template description.
      --acl-template-request-inbound-rules string           An array of inbound rules. (JSON array)
      --acl-template-request-name string                    The ACL template name.
      --acl-template-request-project-id string              Customer project Id. Check your projectId under Resource Management on Equinix Portal. You should have access to a project to see or create assets under it. Equinix will assign a projectId if you do not provide one.
      --request string                                      JSON payload for additional optional fields not exposed as flags
      --uuid string                                         Unique ID of an ACL template (required)
```

## update-device-templatesby-uuid

Update ACL of Virtual Device

Updates or removes the details of ACL templates associated with a device. You must provide the unique ID of an existing virtual device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template update-device-templatesby-uuid [flags]
```

**Options**

```
      --account-ucm-id string                               account-ucm-id field
      --acl-template-request-acl-details string             An array of ACLs. (JSON array)
      --acl-template-request-additional-properties string   acl-template-request-additional-properties (JSON)
      --request string                                      JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string                          Unique Id of a virtual device. (required)
```
