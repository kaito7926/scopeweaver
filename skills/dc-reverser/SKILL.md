---
name: dc-reverser
description: Root pointer for the binary reversing lane. Covers triage, Radare2 fallback, string extraction, packer unpacking, virtualized protectors, symbol risk, ROP, Ghidra deep analysis, and firmware extraction.
---


# Reverser Skill Catalog

## Playbooks
| Skill | Use for |
|---|---|
| ``dc-triage``            | First-pass ELF/PE/Mach-O triage |
| ``dc-firmware``          | Router / IoT firmware extraction |
| ``dc-packer-unpacking``  | UPX / ASPack / Themida / VMProtect |
| ``dc-virtualized-protectors`` | VMProtect / VMP2 / Themida workflow |
| ``dc-rop-chain``         | Gadget hunting for exploit dev |
| ``dc-anti-debug-bypass`` | IsDebuggerPresent, ptrace, NtGlobalFlag |
| ``dc-ghidra``            | Deep Ghidra analysis — decompile, xrefs, imports, P-code |
| ``dc-windows-internals`` | Defensive driver exposure assessment in disposable Windows VMs |
| ``dc-game-security``     | Self-hosted game client, protocol, replay, and server-authority research |

## Workflow
1. Check which reversing tools the active runtime exposes. Hosted runs use an isolated REA/Ghidra companion and mirrored GUI; standalone OSS starts the `reversing` workload for REA native analysis.
2. `bin_identify` — format, arch, NX/PIE
3. `bin_packer` — entropy + signature
4. If packed → follow the packer-unpacking skill, re-identify after unpack
5. `bin_strings` — category=url/ip/crypto/secret/version to seed the graph
6. `bin_symbols_report` — risk bucket classification
7. Version strings → `cve_lookup` + `cve_by_package`
8. In hosted runs, the engagement agent passes a discovered `/workspace` binary to `rea_open_binary` and discovers available native tools with `rea_find_tools`. In standalone OSS, call `rea_find_tools(binary_path, query)` to pin the binary and discover the active Ghidra provider's tools.
9. Inspect functions and cross-references with REA native tools, preserving each Evidence ID and bundle manifest. Hosted GUI visibility is a separate readback claim. In standalone OSS, use `rea_call_tool` for deep analysis and `bin_r2_script` as a fallback when REA is unavailable.
10. Record every observation in the knowledge graph
