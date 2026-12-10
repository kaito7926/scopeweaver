---
name: dc-ad
description: Active Directory attack lane — BloodHound ingestion, Kerberoasting, ADCS ESC scanning, DCSync, LAPS extraction.
---


# AD Operator Skill Catalog

## Playbooks
| Skill | Use for |
|---|---|
| ``dc-bloodhound-query`` | Authorized collection upload, coverage, object and path analysis |
| ``dc-kerberoasting``    | Roast SPN users, crack with hashcat |
| ``dc-asrep-roasting``   | dontreqpreauth users |
| ``dc-adcs-esc1``        | ESC1 template abuse → domain admin |
| ``dc-dcsync``           | Replication rights → krbtgt dump |
| ``dc-laps``             | LAPS local admin password extraction |
| ``dc-netexec``          | NetExec (formerly CrackMapExec) cheatsheet — SMB/WinRM/LDAP/MSSQL modules |

## Collection prerequisites and analysis

1. Check the actual authorized domain, collection access, and active BloodHound runtime. In hosted engagements, use the engagement-isolated `bloodhound_mcp_*` tools. Standalone OSS may instead expose `bhce_*` tools for its local instance.
2. Upload a compatible collection ZIP and verify successful completion. A discovered hostname alone does not populate BloodHound. Inspect collection coverage before interpreting absent results.
3. Use object profiles, exposure search, and bounded shortest paths to identify candidates. Treat replication rights, SPNs, and pre-authentication settings as leads until independently validated.
4. Record evidence. BloodHound graph results alone do not authorize target-facing work or prove compromise.
