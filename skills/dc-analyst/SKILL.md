---
name: dc-analyst
description: Root pointer for the analyst's vulnerability research playbooks and catalog of vuln-class and chain-building skills.
---


# Analyst Skill Catalog

The analyst has specialised playbooks under this tree. Load the one
matching your current hunting lane — don't load them all at once.

## Taint / source-review playbooks
Use when you have source code and are hunting a specific weakness class.

| Skill                                       | Use for                                                        |
|---------------------------------------------|----------------------------------------------------------------|
| ``dc-sql-injection``    | String-concat + format-string → SQL sink                       |
| ``dc-analyst-ssrf``             | User-controlled URL reaches http client                        |
| ``dc-analyst-deserialization``  | pickle / Java ObjectInputStream / .NET BinaryFormatter / YAML  |
| ``dc-analyst-ssti``             | User input rendered by Jinja/Twig/Freemarker/Velocity          |
| ``dc-analyst-xxe``              | XML parser with external entity expansion enabled              |
| ``dc-path-traversal``   | User input reaches filesystem path                             |
| ``dc-prototype-pollution`` | JS merge / assign / clone of untrusted object                 |
| ``dc-analyst-command-injection``| User input → shell, exec, system                              |
| ``dc-analyst-idor``             | Missing authorization check on object reference                |
| ``dc-auth-bypass``      | Broken auth state machine, missing session checks              |
| ``dc-prompt-injection`` | LLM prompts built from untrusted input                         |

## Research expansion playbooks

| Skill | Use for |
|---|---|
| ``dc-patch-diff`` | Pinned vulnerable-to-fixed differential testing and variant analysis |
| ``dc-pattern-exhaustion`` | Independent validation of related root-cause candidates |

## Chain playbooks
Use when you have a bag of individual findings and want to combine them
into a critical impact chain.

| Skill                                       | Use for                                                        |
|---------------------------------------------|----------------------------------------------------------------|
| ``dc-ssrf-to-rce``  | SSRF → metadata → IAM → RCE                                |
| ``dc-xss-to-takeover`` | Self-XSS → CSRF → admin creds                            |
| ``dc-cred-reuse``   | Low-priv cred → service pivot → domain admin               |
| ``dc-idor-to-priv-esc`` | IDOR on settings → role elevation                      |

## Technique selection

Identify the target's language / framework and select the matching
vuln-class skill. Chain playbooks require individual findings whose
prerequisites and effects can be combined into a complete impact path.
