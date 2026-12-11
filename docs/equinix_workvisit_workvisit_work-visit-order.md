## equinix workvisit workvisit work-visit-order

Schedule Work Visit

### Synopsis

The Post work visit API creates a work visit request to grant IBX visitors access for up to two weeks. This can only be done under a user with 'IBX Access Services Request' permission. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix workvisit workvisit work-visit-order [flags]
```

### Options

```
      --authorization string                                     authorization field
      --body-additional-properties string                        body-additional-properties (JSON)
      --body-attachments string                                  Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API (JSON array)
      --body-contacts string                                     Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. Only username and contactType are valid for ordering and notification contacts, all other attributes will be ignored. <br> <br> Technical contact is optional. workPhoneCountryCode, workPhone and workPhonePrefToCall attributes are mandatory for Technical Contact(when Provided).  <br><br>  If notification contact is not available to pass, please use ordering contact as notification contact also. <br> (JSON array)
      --body-customer-reference-number string                    You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string           body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                           body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                             body-ibx-location-ibx
      --body-service-details-additional-details string           Any additional information related to work visit
      --body-service-details-additional-properties string        body-service-details-additional-properties (JSON)
      --body-service-details-open-cabinet[=true|false]           body-service-details-open-cabinet
      --body-service-details-schedule string                     body-service-details-schedule (JSON)
      --body-service-details-supervision-required[=true|false]   body-service-details-supervision-required
      --body-service-details-visitors string                     body-service-details-visitors (JSON array)
  -h, --help[=true|false]                                        help for work-visit-order
      --request string                                           JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix workvisit workvisit](equinix_workvisit_workvisit.md)	 - Manage workvisit resources

