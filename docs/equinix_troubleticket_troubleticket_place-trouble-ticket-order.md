## equinix troubleticket troubleticket place-trouble-ticket-order

If you are experiencing an issue that is impacting your service, please enter your information and submit a trouble ticket

### Synopsis

If you are experiencing an issue that is impacting your service, please enter your information and submit a trouble ticket

Use --request flag to provide optional JSON payload fields.

```
equinix troubleticket troubleticket place-trouble-ticket-order [flags]
```

### Options

```
      --authorization string                                                                     authorization field
      --body-additional-properties string                                                        body-additional-properties (JSON)
      --body-attachments string                                                                  Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API (JSON array)
      --body-contacts string                                                                     Use this array to pass ordering contact, notification contacts and technical contact. Ordering contact and notification contact are mandatory.Only one ordering contact, technical contact are allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal (JSON array)
      --body-customer-reference-number string                                                    You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string                                           body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                                                           body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                                                             body-ibx-location-ibx
      --body-service-details-additional-details string                                           Use this field to enter any information that applies to this trouble ticket request.
      --body-service-details-additional-properties string                                        body-service-details-additional-properties (JSON)
      --body-service-details-call-from-cage[=true|false]                                         Allow the technician to call from the cage.
      --body-service-details-incident-date-time string                                           body-service-details-incident-date-time (JSON)
      --body-service-details-need-support-from-a-submarine-cable-station-engineer[=true|false]   This flag is only applicable to Submarine Cable IBXs
      --body-service-details-problem-code string                                                 body-service-details-problem-code
      --body-service-details-service-name string                                                 Subcategory for managed services. It will be a mandatory field for managed services trouble ticket
  -h, --help[=true|false]                                                                        help for place-trouble-ticket-order
      --request string                                                                           JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix troubleticket troubleticket](equinix_troubleticket_troubleticket.md)	 - Manage troubleticket resources

