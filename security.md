# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values such as uid go to the database through ? placeholders (DB.Query(sql, uid)), never fmt.Sprintf into the query string.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-escape -->
### sec-template-escape — Let html/template escape request data

Pass request-derived values to templates as plain strings and keep the HTML/JS skeleton in the template file. Never wrap request data in template.HTML or build inline JS with Sprintf.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-secrets-env -->
### sec-secrets-env — Keep credentials out of the repo

DB passwords and seed-user/OTP credentials are read from GOVWA_* environment variables (hashed at runtime where needed), and committed config and README samples stay empty. Rotate anything that was ever committed.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-allowlist -->
### sec-cors-allowlist — No wildcard CORS with credentials

RenderAsJson sends no CORS headers by default and only echoes a single explicit origin from GOVWA_CORS_ALLOWED_ORIGIN. Extend that allowlist instead of reintroducing Access-Control-Allow-Origin: *.
<!-- /harness-remediation -->
