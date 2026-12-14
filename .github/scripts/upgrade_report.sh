#!/usr/bin/env bash
# Find the first failed step of the SDK upgrade. Write the sticky comment text.
# Inputs (environment): OUTCOME_<STEP> for each step, VERSION, RUN_URL,
# REPORT_PATH, GITHUB_OUTPUT.
set -euo pipefail

# Each entry: step name | what failed | next steps
steps=(
  "BUMP|Edit go.mod to require the new SDK version|Check that the version exists. Run \`go mod edit -require=github.com/equinix/equinix-sdk-go@${VERSION}\` locally."
  "TIDY|\`go mod tidy\` failed|The new SDK version may need a newer Go version or may conflict with other dependencies. Run \`go mod tidy\` locally and read the error."
  "REGENERATE|Regenerate service descriptions failed|The SDK may have renamed or removed a service, or changed its API in a way that breaks \`cmd/extract-descriptions\`. Run \`make generate-all\` locally."
  "FORMAT|\`make fmt\` failed|Run \`make fmt\` locally and fix the files that it reports."
  "BUILD|\`make build\` failed|The SDK may contain breaking API changes. Run \`make build\` locally, then update the code in \`cmd/\` and \`internal/\` to match the new SDK."
  "DOCS|\`make docs\` failed|Run \`make docs\` locally and read the error."
  "TEST|Unit tests failed|Run \`go test -skip '^TestE2E_' ./...\` locally. Check the SDK release notes for behavior changes."
)

failed=false
for entry in "${steps[@]}"; do
  IFS='|' read -r name what next <<<"$entry"
  var="OUTCOME_${name}"
  if [ "${!var:-}" = "failure" ]; then
    failed=true
    {
      echo "### SDK upgrade to ${VERSION} needs manual work"
      echo
      echo "**Failed step:** ${what}"
      echo
      echo "**Suggested next steps:**"
      echo
      echo "1. Open the [workflow run](${RUN_URL}) and read the log of the failed step."
      echo "2. ${next}"
      echo "3. Push the fix to this branch."
      echo "4. Mark this pull request as ready for review."
      echo
      echo "Steps that follow the failed step did not run. Files in this branch can be incomplete."
    } >"$REPORT_PATH"
    break
  fi
done

echo "failed=${failed}" >>"$GITHUB_OUTPUT"
