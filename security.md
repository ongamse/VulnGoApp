# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request and cookie values must reach SQL only as bound arguments (a constant query with `?` placeholders passed to DB.Query), never through fmt.Sprintf or concatenation.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-escape -->
### sec-template-escape — Let html/template escape request data

Pass plain values to templates so html/template applies HTML and JS context escaping. Never wrap request-derived strings in template.HTML or build script blocks with Sprintf.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-secrets-env -->
### sec-secrets-env — Load credentials from the environment

Do not commit passwords, seed credentials or OTP values or their digests. Read them at runtime from GOVWA_* environment variables, fail closed when unset, and rotate anything that was already committed.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-allowlist -->
### sec-cors-allowlist — No wildcard CORS with credentials

Do not send Access-Control-Allow-Origin: * together with Allow-Credentials: true. JSON responses are same-origin by default; if cross-origin access is needed, echo an explicitly allowlisted Origin.
<!-- /harness-remediation -->
