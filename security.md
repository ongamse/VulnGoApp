# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request-derived values (cookies, form fields) must be passed to DB.Query as bound `?` arguments, as SafeQueryGetData does, never formatted into the SQL string.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-html-template-data -->
### sec-html-template-data — Pass request data to html/template as data

Handlers pass request values as plain template data and keep markup and script blocks in the template, so html/template escapes by context. Do not build HTML or JS with fmt.Sprintf or cast request data to template.HTML.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-secrets-env -->
### sec-secrets-env — Load credentials from the environment

DB, seed-user and OTP credentials are read in util/config from GOVWA_* environment variables and fail closed when unset. Never commit them to config.json, README samples, seed SQL or source literals.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-allowlist -->
### sec-cors-allowlist — Reflect only allowlisted CORS origins

util.RenderAsJson takes the request and echoes Origin only when it matches the configured web origin or GOVWA_ALLOWED_ORIGINS, with Vary: Origin. Credentials are never combined with a wildcard origin.
<!-- /harness-remediation -->
