# Checky

A small Linux system monitor written in Go.

## Installation

```bash
git clone <repository-url>
cd checky

go build -o checky .
sudo install -m 755 checky /usr/local/bin/checky
```

## Usage

```bash
checky -cpu
checky -cpu --long

checky -mem
checky -mem --long

checky --help
```

## Requirements

- Linux
- Go
