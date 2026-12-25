# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values such as uid go to the database as bound `?` arguments (`DB.Query(sql, uid)`), never through `fmt.Sprintf` into the statement.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-html-template-encoding -->
### sec-html-template-encoding — Let html/template encode request data

Handlers pass plain values to templates (templates/template.xss1.html, template.xss2.html) so html/template applies HTML, attribute and JS encoding. Never wrap request data in `template.HTML` or build markup or script with string formatting.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-env-credentials -->
### sec-env-credentials — Load credentials from the environment

Passwords, seed-user credentials and the CSA OTP come from `GOVWA_*` environment variables read in util/config/config.go, and code that needs them fails closed when they are unset. Do not commit credential literals or hashes; rotate any value that was already committed.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-same-origin -->
### sec-cors-same-origin — Keep CORS same-origin by default

util.RenderAsJson sends no `Access-Control-Allow-*` headers, so JSON endpoints are same-origin. If cross-origin access is needed, echo an origin from an env-configured allowlist, never `*` together with credentials.
<!-- /harness-remediation -->
