# LGTM Windows - hardened read-only preview

This is a **native Windows x64 read-only companion** inside a fork of [kunkka19xx/lgtm](https://github.com/kunkka19xx/lgtm). It is **not** feature-equivalent to the original Zig TUI. The upstream Zig source remains in this fork, but its non-Windows publishing workflows have been removed here.

## Scope and security posture

- Read-only commands: `diff`, `status`, `risk`, and `watch [seconds]`, plus an interactive terminal view.
- **No arbitrary Git passthrough**, no built-in `push`, `clone`, `commit`, `checkout`, update hooks, remote transfers, downloads, telemetry, or application network client.
- Runs Git for Windows as a subprocess with a 30-second limit, 8-MiB stdout cap, constrained Git environment, and execution-relevant configuration overrides.
- Disables external diff commands and Git textconv; sanitizes untrusted output before writing to the terminal.
- Source uses only the Go standard library; Go **1.27.5** is used for the build, with networked module resolution disabled.
- All GitHub Actions used by the Windows workflow are pinned to commit SHA. Builds include SHA-256 and a GitHub artifact provenance attestation.

This is defense-in-depth, **not a security certification**. Do not run it with elevated privileges or against untrusted repositories on sensitive workstations. Git for Windows and the host OS must be trusted, patched, and configured by the organization.

## Download the binary

1. Open the [Windows build workflow](https://github.com/dungTudonghoa/lgtm-windows/actions/workflows/windows-native.yml).
2. Select a **successful push-to-main run** after security hardening.
3. Download the artifact **`lgtm-windows-x64-secure`**, unzip `lgtm.exe`, `SHA256SUMS.txt`, and `BUILD-INFO.txt`.
4. On an Internet-connected trusted staging machine, verify provenance with the GitHub CLI:

   ```powershell
   gh attestation verify .\lgtm.exe -R dungTudonghoa/lgtm-windows
   Get-FileHash .\lgtm.exe -Algorithm SHA256
   ```

5. Compare the SHA-256 with `SHA256SUMS.txt`, and separately record the trusted hash. **A hash in the same archive only checks consistency, not authenticity**.
6. Scan the archive and extracted `.exe` on the staging PC with an approved, up-to-date malware scanner before putting them on USB.

## Run in Git Bash on an isolated Windows host

Requires Windows 10/11 x64 and an approved, patched **Git for Windows** installation. WSL, Zig, Python, Node, Go, and Internet access are **not** required at runtime.

Put the verified executable in a local non-writable-by-untrusted-users directory, such as `C:\Tools\lgtm\`. In Git Bash:

```bash
/c/Tools/lgtm/lgtm.exe --version
cd /c/work/trusted-project
/c/Tools/lgtm/lgtm.exe diff
/c/Tools/lgtm/lgtm.exe status
/c/Tools/lgtm/lgtm.exe risk
/c/Tools/lgtm/lgtm.exe
```

Interactive view accepts a command **followed by Enter**: `n` next file, `p` previous, `a` all, `/word` search, `r` refresh, `s` status, `q` quit.

Attempting `lgtm.exe push` or extra flags such as `lgtm.exe diff --ext-diff` exits with code 2.

## Build from source (on a separate trusted build host)

Requires Go **1.27.5**. This module has **no third-party Go dependencies**:

```bash
cd windows
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test ./...
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o lgtm.exe ./cmd/lgtm
```

The build workflow itself runs on a Windows runner, performs tests and `go vet`, and provides the attested output. A matching checksum does not guarantee the source code is safe.

## Security checklist for USB transfer

See [the dedicated air-gap transfer checklist](docs/OFFLINE-WINDOWS-TRANSFER.md). At minimum:

- Stage/download on a trusted and fully patched machine, verify build attestation while online, and record the checksum.
- Scan using an up-to-date antivirus tool and an approved USB transfer workflow.
- Disable Windows AutoPlay; use a dedicated USB, preferably one with a physical write-protect switch.
- Re-check the hash after copying to the Windows target and scan with the local endpoint-protection solution.
- Copy to the local disk before execution; run only as a standard user.
- Do not carry sensitive projects, credential files, SSH keys or user secrets through public GitHub.

## Limitations

This preview is not a complete port of upstream `lgtm`. No vim-motion TUI, agent/tmux handoff, inline comment anchors, snapshots or GitHub integration are implemented. `risk` is a limited test-change heuristic, **not** antivirus. Git itself can potentially interact with host-level helpers under unusual configurations; use controlled projects and endpoints.

## License

Apache-2.0. The upstream repository is [kunkka19xx/lgtm](https://github.com/kunkka19xx/lgtm).
