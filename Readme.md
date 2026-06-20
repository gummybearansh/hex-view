# Hex Inspector (`hex-view`)

> *Mastering the underlying physics of computer science and backend engineering. Zero frameworks. Pure logic.*

A terminal-native, zero-dependency command-line utility written in pure Go. This tool acts as a functional clone of the classic UNIX `xxd` command, allowing developers to inspect the raw binary byte stream of any file on disk. 

It safely reads files of any size using controlled memory buffers and strictly formats the output into memory offsets, hex pairs, and terminal-safe ASCII representations.

## 🧠 Under the Hood (System Internals)
This tool wasn't built to just print text; it was built to manipulate system memory directly. Core concepts implemented:
* **OS Interfacing:** Manual file descriptor allocation and defer-based resource cleanup.
* **Buffer Management:** Fixed-size 16-byte memory chunking to prevent RAM exhaustion on massive files.
* **Pointer & Slice Operations:** Safe array slicing to prevent memory ghosts and out-of-bounds panics on the final EOF read.
* **Hexadecimal Mathematics:** Dynamic padding calculation to prevent terminal UI collapse on uneven byte counts.
* **ASCII Guardrails:** Pre-computation of decimal byte values to filter out unprintable control characters (like `0x00` Null or `0x07` Bell) that corrupt terminal emulators.

## ⚡ Installation (macOS & Linux)

Since this is a system-level tool compiled to raw machine code, you do not need the Go runtime to execute it once compiled.

**1. Clone the repository**
```bash
git clone [https://github.com/gummybearansh/hex-view.git](https://github.com/gummybearansh/hex-view.git)
cd hex-view
```

**2. Compile the binary**
Compile the Go source code into an optimized executable for your specific CPU architecture:
```bash
go build -o hex-view main.go
```

**3. Install globally**
Move the compiled binary into your system's `PATH` so it can be executed from any directory:
```bash
sudo mv hex-view /usr/local/bin/
```

## 🛠️ Usage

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

## 👤 Author
**Ansh Lachhwani**
* Building uncompromising backend infrastructure.
