# flac2mp3

A fast, parallel FLAC-to-MP3 converter. Recursively converts FLAC files to MP3 VBR V0 (~245 kbps) using ffmpeg, preserving directory structure, metadata, and album art.

## Features

- Parallel conversion using a configurable worker pool (defaults to number of CPUs)
- Preserves directory structure in the output
- Copies all metadata and embedded cover art
- Strips `[FLAC]` tags from output directory names
- Skips files that have already been converted

## Requirements

- [ffmpeg](https://ffmpeg.org/) with libmp3lame support, available in PATH

## Usage

```
flac2mp3 <directory>
flac2mp3 -input <directory> [-output <directory>] [-workers <n>]
```

### Flags

| Flag | Description | Default |
|------|-------------|---------|
| `-input` | Input directory containing FLAC files | (required) |
| `-output` | Output directory | Input directory with `-mp3` suffix |
| `-workers` | Number of parallel conversions | Number of CPUs |
| `-version` | Print version and exit | |

### Example

```sh
flac2mp3 ~/music/albums
```

This converts all FLAC files under `~/music/albums/` and writes MP3s to `~/music/albums-mp3/`, mirroring the subdirectory layout.

## Building

```sh
# Build for the current platform
go build -o flac2mp3 .

# Cross-compile for Linux and Windows (amd64 + arm64)
./build.sh [version]
```

## License

MIT
