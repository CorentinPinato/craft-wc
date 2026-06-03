# Description

Crafting a `wc` command for educational purposes.

https://codingchallenges.fyi/challenges/challenge-wc

## Setup

**Prerequisites**: Go 1.25+

```bash
git clone <url>
cd craft-wc
go build -o craft-wc
```

## Usage

```
./craft-wc [-clw] <file>
```

| Flag | Description |
|---|---|
| (none) | Lines, words, and bytes |
| `-c` | Count bytes |
| `-w` | Count words |
| `-l` | Count lines |

### Examples

| Command | Output |
|---|---|
| `./craft-wc testdata/hello.txt` | ` 1 2 12 testdata/hello.txt` |
| `./craft-wc -l testdata/hello.txt` | ` 1 testdata/hello.txt` |
| `./craft-wc -w testdata/hello.txt` | ` 2 testdata/hello.txt` |
| `./craft-wc -c testdata/hello.txt` | ` 12 testdata/hello.txt` |
| `./craft-wc -x testdata/hello.txt` | `invalid argument: -x` |
| `./craft-wc nonexistent.txt` | `open nonexistent.txt: no such file or directory` |
| `./craft-wc` | `usage: craft-wc [-clw] <file>` |

## Running Tests

### Run all tests

```bash
go test -v ./...
```

### Run individual test file

```bash
go test -v ./ -run TestCount
```

### Run specific test case

```bash
go test -v ./ -run TestCountBytes/hello_world
```


