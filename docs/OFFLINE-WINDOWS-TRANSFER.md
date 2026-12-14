# Offline Windows transfer and execution checklist

**Scope:** transferring only the hardened Windows `lgtm.exe` preview to a disconnected Windows computer through USB. This does **not** authorize bypassing your organization's media-transfer or endpoint-security policy.

## Staging (Internet-connected, trusted PC)

- [ ] Use the successful Windows build workflow from the intended source commit. Never take a binary from an unknown ZIP or email attachment.
- [ ] On the staging PC, verify GitHub artifact provenance: `gh attestation verify .\lgtm.exe -R dungTudonghoa/lgtm-windows`.
- [ ] Record the build's **full commit SHA** and SHA-256 of `lgtm.exe` in a separately controlled log. SHA-256 in the same archive does not alone prove authenticity.
- [ ] Check `BUILD-INFO.txt` for the expected build version and inspect any unexpected module dependencies.
- [ ] Update Windows Defender/approved antivirus and scan the extracted ZIP contents and `lgtm.exe`. A negative scan is not a guarantee.
- [ ] Review the Windows Git client version and patch level to be used on the target.

## USB handling

- [ ] Use dedicated, known-origin media; ideally use physical write protection after writing.
- [ ] Disable AutoPlay/AutoRun on the target. Prefer an organization-approved intermediary scanner when available.
- [ ] Transfer only the approved `lgtm.exe` and manifest; exclude repositories, logs, tokens, private SSH keys, and other unnecessary files.

## On the isolated Windows host (PowerShell)

1. Inspect and scan the USB using approved endpoint protection.
2. Check the SHA-256 before copying:

   ```powershell
   Get-FileHash E:\lgtm.exe -Algorithm SHA256
   ```

3. Compare against the separately recorded trusted hash. Stop immediately if different.
4. Copy to a local directory restricted to authorized users. Do not execute directly from the USB.
5. Run as a **non-administrator**, using only trusted Git repositories:

   ```powershell
   C:\Tools\lgtm\lgtm.exe --version
   C:\Tools\lgtm\lgtm.exe -C C:\Work\trusted-project diff
   ```

6. Optional: use Windows Defender custom scan, where allowed:

   ```powershell
   Start-MpScan -ScanType CustomScan -ScanPath 'E:\'
   ```

7. Record approval and copy/scan date in the organization's change log.

## Operational guardrails

- Do not trust `lgtm.exe risk` as malware detection; it only flags a narrow set of test-file changes.
- Do not run as local Administrator.
- Do not open downloaded/unreviewed Git repositories containing user-controlled `.git` files on sensitive machines.
- Keep the machine's network restrictions and application controls in place; do not add antivirus exclusions.
- Use your organization's incident procedure if hashes differ, malware is detected, or unexpected execution/network activity occurs.

## What can and cannot be claimed

The hardened preview removes command passthrough, disables Git external diff/textconv and fsmonitor execution, limits command runtime/output, and sanitizes terminal output. These measures reduce risk but do not provide a malware-free guarantee, exhaustive Git-hardening proof, code-signing certificate, or authorization to import unapproved software.
