# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-seed-credentials-env -->
### sec-seed-credentials-env — Supply seed credentials from the environment

Seed user password hashes and the CSA verification hash are read from GOVWA_ADMIN_PASSWORD_HASH, GOVWA_USER1_PASSWORD_HASH and GOVWA_CSA_CODE_HASH and fail closed when unset; seed rows are inserted with bound parameters. Document any new seed credential in the README and docker-compose env instead of embedding it in code.
<!-- /harness-remediation -->
