## equinix support case modify-case-by-id

Modify Case

### Synopsis

Adds a note and optional attachments to an existing case. To include attachments, first upload each file with the [Attachments File](/api-catalog/attachmentsv1/#tag/Attachments/operation/createAttachment) endpoint, then reference the returned values in the `attachments` array: `attachmentId` maps to `id` and `attachmentName` maps to `name`. Do not set the `purpose` query parameter on the upload request; it is not used for support cases. Use this operation to provide additional information, updates, or supporting details related to the case.

Use --request flag to provide optional JSON payload fields.

```
equinix support case modify-case-by-id [flags]
```

### Options

```
  -h, --help[=true|false]                          help for modify-case-by-id
      --id string                                  Case or Order Number. (required)
      --modify-case-additional-properties string   modify-case-additional-properties (JSON)
      --modify-case-attachments string             File(s) attached to the case. e.g. picture of broken device, scanning of a bill or charge, etc... (JSON array)
      --modify-case-text string                    Enter any modification details/additional notes to the technician.
      --request string                             JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix support case](equinix_support_case.md)	 - Manage case resources

