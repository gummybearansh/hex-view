# Hex Inspector (`hex-view`) 🕵️‍♂️

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
[![CLI Utility](https://img.shields.io/badge/CLI_Utility-Terminal-336699?style=for-the-badge&logo=gnu-bash)](#)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)](https://opensource.org/licenses/MIT)

A terminal-native, zero-dependency command-line utility written in pure Go. This tool acts as a functional clone of the classic UNIX `xxd` command, allowing developers to inspect the raw binary byte stream of any file on disk. 

It safely reads files of any size using controlled memory buffers and strictly formats the output into memory offsets, hex pairs, and terminal-safe ASCII representations. Zero frameworks. Pure logic.

## 🚀 The Tech Real: How it Works

This tool wasn't built to just print text; it was engineered to manipulate system memory directly. Here's a look at the core architecture:

- **OS Interfacing & Resource Management:** Manual file descriptor allocation and defer-based resource cleanup ensures strict memory safety at the kernel level.
- **Buffer Management (OOM Prevention):** Implements fixed-size 16-byte memory chunking. This guarantees the application footprint remains completely flat and prevents RAM exhaustion even when parsing gigabyte-scale payloads.
- **Pointer & Slice Operations:** Employs precision array slicing to prevent memory ghosts and out-of-bounds panics on the final EOF read, perfectly capping the byte map.
- **Hexadecimal Mathematics:** Dynamic padding calculation mathematically offsets spaces to prevent terminal UI collapse on uneven byte counts, maintaining a flawless grid.
- **ASCII Guardrails:** Pre-computes decimal byte values to filter out unprintable control characters (like `0x00` Null or `0x07` Bell) that inherently corrupt terminal emulator states.

## ⚡ Tech Stack

- **Backend System:** Pure `Go`. Built for raw machine-code compilation and zero-dependency execution.
- **Standard Library Only:** Uses raw `os`, `io`, and `fmt` packages for direct byte manipulation without any bloatware.

## 🛠️ Quick Start (macOS & Linux)

Since this is a system-level tool compiled to raw machine code, you do not need the Go runtime to execute it once compiled.

```bash
# Clone the repository
git clone https://github.com/gummybearansh/hex-view.git
cd hex-view

# Compile the binary to native machine code
go build -o hex-view main.go

# Install globally to your PATH
sudo mv hex-view /usr/local/bin/
```

## 🎮 Interacting with the System

Once installed, you can point the tool at any file format (text, binary, image, video).

```bash
hex-view <filename>
```

**Example Output:**
```text
$ hex-view sample.txt
00000000: 4865 6c6c 6f20 576f 726c 6421 0a00 0000  Hello World!....
00000010: 5468 6973 2069 7320 7261 7720 6d65 6d6f  This is raw memo
00000020: 7279 2e0a __ __ __ __ __ __ __ __ __ __  ry..
```

<br>
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=timeGradient&height=120&section=footer&text=Built%20by%20Gummybearansh:%20Building%20uncompromising%20backend%20infrastructure&fontSize=24&fontAlignY=38&animation=fadeIn" width="100%"/>
</div>
