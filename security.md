# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request-derived values (cookies, form fields) must be passed to DB.Query as bound placeholders, never formatted into the SQL string.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-html-escape -->
### sec-html-escape — Escape request data in HTML templates

Do not wrap request data in template.HTML after a regex filter; escape it with html.EscapeString or pass plain strings so html/template escapes by context.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-secret-env -->
### sec-secret-env — Load secrets from the environment

Expected OTP digests and similar credentials are read from environment variables (passed through docker-compose) and compared in constant time, failing closed when unset. Rotate any value that was committed.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-no-wildcard-cors -->
### sec-no-wildcard-cors — No wildcard CORS

JSON responses emit no Access-Control-Allow-Origin wildcard. If cross-origin access is needed, check the request Origin against an allowlist and set Vary: Origin.
<!-- /harness-remediation -->
