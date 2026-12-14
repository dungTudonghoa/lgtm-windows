# LGTM Windows (preview)

This is a **native Windows preview companion** maintained inside a fork of [kunkka19xx/lgtm](https://github.com/kunkka19xx/lgtm). The original Zig source is preserved. **This is not a complete port of the upstream TUI**.

## Download

On this repository's **Actions** tab, open the latest successful **Windows native preview** run and download the \`lgtm-windows-x64\` artifact. Unzip \`lgtm.exe\`. The workflow builds and smoke-tests on a Windows runner. Alternatively, build it from source.

Requires **Windows 10/11 (x64)** and **Git for Windows**. Does **not** require WSL2, Zig, Python, Node or an Internet connection at runtime.

## Using Git Bash

1. Place \`lgtm.exe\` in a local folder (e.g. \`C:\Tools\lgtm\`). Scan and check the SHA-256 before copying it to isolated workstations.
2. Add that folder to your Windows PATH or use a full path. In Git Bash, \`/c/Tools/lgtm/lgtm.exe --version\`.
3. Open a local Git repository using Git Bash: \`cd /c/work/my-project\`.
4. Run \`lgtm.exe\`, \`lgtm.exe diff\`, \`lgtm.exe status\`, \`lgtm.exe risk\`, or \`lgtm.exe watch 2\`.

Interactive mode uses **line commands followed by Enter**: \`n\` next, \`p\` previous, \`a\` all files, \`/term\` highlight, \`r\` refresh, \`s\` status, \`q\` quit. This avoids needing POSIX terminal raw-mode emulation. ANSI colors work best in Git Bash/Windows Terminal.

Other \`lgtm <git arguments>\` are passed directly to \`git\` (without a shell). Use \`lgtm.exe -C PATH diff\` to specify a repository directory.

## What works in preview

- Read tracked, staged, unstaged, and untracked text changes; select changed files and view colored diffs.
- Refresh interactively or use periodic \`watch\` mode.
- Basic test-risk heuristic: reports deleted test files and warns when source files change with no test-file changes.
- Git command passthrough, build to a single \`lgtm.exe\`.

## Not yet implemented

- Upstream's full vim-motion TUI, inline comment anchors, tmux/agent handoff, snapshots, forge integration, OSC 52 clipboard support and feature parity.
- Automatic antivirus/security verification; the risk command is **not** a malware scan.

## Building from source

Go 1.22+ needed **only on the build machine**:

\`\`\`sh
cd windows
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o lgtm.exe ./cmd/lgtm
\`\`\`

On Windows PowerShell, use \`go build -o lgtm.exe ./cmd/lgtm\` from \`windows\`.

## Offline/USB checklist

- Download source from a known commit and a successful CI artifact; ideally verify checksums from an independently trusted channel.
- Scan with updated Windows Defender or an approved malware scanner on a staging PC.
- Disable AutoPlay and keep USB dedicated to transfers.
- On Windows: \`Get-FileHash .\lgtm.exe -Algorithm SHA256\`; compare with the SHA-256 from the build artifact.
- Do not execute untrusted scripts and do not assume a matching checksum makes code safe.

## License / attribution

The upstream repository is Apache-2.0 licensed. The new \`windows/\` preview implementation is also Apache-2.0 licensed. Upstream project: kunkka19xx/lgtm.
