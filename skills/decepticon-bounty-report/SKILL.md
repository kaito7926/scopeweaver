---
name: decepticon-bounty-report
description: Draft a bug bounty or authorized pentest report from an existing ScopeWeaver finding and recorded evidence.
---

# Bug bounty report formatter

Use the existing ScopeWeaver finding and evidence supplied by the reviewer. Confirm that the asset and activity fall within the approved pentest scope or bug bounty program rules. Mark missing evidence and scope details for reviewer follow-up. Prepare a draft for review.

## Report structure

1. **Title.** Name the affected component, weakness, and demonstrated effect.
2. **Summary.** State what happened and identify the affected package, version, or asset. Include the observed testing date and environment when known.
3. **Evidence.** Cite existing records, state the observed and expected behavior, and label any uncertainty. Redact credentials, tokens, personal data, and unrelated customer data from excerpts.
4. **Impact and severity.** Describe the demonstrated effect and relevant preconditions. If the destination requires CVSS, identify the version and justify each metric with evidence.
5. **Remediation.** Describe the security control to restore and how a maintainer can confirm the fix with defensive checks.

Use the program's current submission fields. For HackerOne, include the relevant weakness category when known. For Bugcrowd, use its Vulnerability Rating Taxonomy. For GitHub Security Advisories, identify affected and patched versions if verified. For Immunefi, use the impact categories listed by the program.

Adapted from the Decepticon bug bounty report formatter. See `THIRD_PARTY_NOTICES.txt` for source and license information.
