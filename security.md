# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values such as uid must be passed as bound placeholders (DB.Query(sql, uid)), never formatted into the SQL string. Follow the pattern already used by SafeQueryGetData.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-escape -->
### sec-template-escape — Let html/template escape request data

Pass request-derived values to templates as plain data and keep markup and script blocks inside the template files. Do not wrap request data in template.HTML or build HTML or JS with fmt.Sprintf.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-csa-otp-env -->
### sec-csa-otp-env — Keep OTP digests out of source

The client-side auth OTP digest is read from GOVWA_CSA_OTP_HASH, fails closed when unset, and is compared in constant time. Rotate the OTP, since the old digest is still in git history.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-same-origin -->
### sec-cors-same-origin — No wildcard CORS on JSON responses

RenderAsJson no longer sends Access-Control-Allow-Origin: * with credentials. If cross-origin access is ever needed, add an explicit origin allowlist from config.
<!-- /harness-remediation -->
