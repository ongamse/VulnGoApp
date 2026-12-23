# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-html-template-data -->
### sec-html-template-data — Pass request data to html/template as data

Do not wrap request-derived strings in template.HTML or build markup/script with fmt.Sprintf. Pass plain values as template data and let html/template apply contextual HTML/JS escaping; keep the markup in the template files.
<!-- /harness-remediation -->
