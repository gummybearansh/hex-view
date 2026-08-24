# Hex Inspector

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
[![CLI](https://img.shields.io/badge/CLI-Terminal-336699?style=for-the-badge)](#)

> *A terminal-native command-line utility to safely inspect raw binary byte streams of any file on disk.*

## 🏗️ Engineering Showcase
- **OOM Prevention:** Fixed-size 16-byte memory chunking keeps RAM footprint completely flat, regardless of file size.
- **Memory Safety:** Precision array slicing prevents out-of-bounds panics on final EOF reads.
- **Terminal UI Guardrails:** Pre-computes byte values to filter out control characters (like `0x00` or `0x07`) that corrupt terminal emulators.

## ⚙️ Tech Stack
- **Core:** Pure Go
- **I/O:** `os` and `io` standard libraries

## 🚀 Steps to Run
1. `git clone https://github.com/gummybearansh/hex-view.git`
2. `cd hex-view`
3. `go build -o hex-view main.go`
4. `./hex-view <filename>`

<br>
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=timeGradient&height=80&text=Built%20by%20Gummybearansh:%20Building%20uncompromising%20backend%20infrastructure&fontSize=18&fontColor=ffffff&fontAlignY=50" width="100%"/>
</div>
