---
name: decepticon-dfir-evidence
description: Review existing incident response evidence and document how strongly it supports a finding.
---

# Digital forensics evidence review

Review evidence supplied for the authorized investigation. Work from copies and keep parsed records traceable to the original artifact.

## Record evidence provenance

For each artifact, record its source, acquisition timestamp, integrity hash, timezone, known clock offset, collection gaps, and parser version where available. Pick the evidence source that can answer the question, such as host event logs for process activity or network records for connection timing.

## Correlate and report

- Prefer shared process, request, or session identifiers when linking events. Treat events close in time as a lead requiring corroboration.
- Consider retention, collection failures, and parser limits when interpreting missing events.
- Check the context of indicator matches, such as path, signer, ownership, or observed behavior.
- Record the observation, supporting artifact, interpretation, confidence, and evidence still needed for each conclusion.

Adapted from the Decepticon forensicator specialist methods. See `THIRD_PARTY_NOTICES.txt` for source and license information.
