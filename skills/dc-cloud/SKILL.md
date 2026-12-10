---
name: dc-cloud
description: Cloud exploitation lane — AWS IAM privesc, S3 takeover, k8s RBAC abuse, Terraform state leaks, cloud metadata pivoting.
---


# Cloud Hunter Skill Catalog

## Playbooks
| Skill | Use for |
|---|---|
| ``dc-aws-iam-enum``      | IAM enumeration + privesc |
| ``dc-s3-takeover``       | Dangling bucket / subdomain takeover |
| ``dc-k8s-pivot``         | Pod escape, RBAC abuse, hostPath |
| ``dc-terraform-state-leak`` | Exposed state file exploitation |
| ``dc-imds-pivot``        | SSRF → metadata → IAM role |

## Workflow (authenticated engagement)
1. `bash("aws sts get-caller-identity")`
2. `bash("aws iam list-attached-user-policies --user-name <me>")`
3. For each attached policy: fetch JSON and `iam_policy_audit`
4. Feed Terraform state via `bash("aws s3 cp s3://bucket/terraform.tfstate -")` → `tfstate_audit`
5. `bash("kubectl get pods -A -o json")` → `k8s_audit`
6. Every privesc primitive → kg_add_node + chain edges

## Workflow (post-SSRF)
1. `metadata_endpoints("aws")` for the target cloud
2. Pivot URL one at a time via the SSRF vector
3. Confirmed creds → `credential` node + `leaks` edge from the SSRF vuln
4. `plan_attack_chains(promote=True)` to see the full path
