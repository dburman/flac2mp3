package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

var (
	version       = "dev"
	regexpFlacTag = regexp.MustCompile(`(?i)\[flac\]`)
)


func main() {
	showVersion := flag.Bool("version", false, "Print version and exit")
	inputDir := flag.String("input", "", "Input directory containing album subdirectories with FLAC files")
	outputDir := flag.String("output", "", "Output directory (default: input directory with '-mp3' suffix)")
	workers := flag.Int("workers", runtime.NumCPU(), "Number of parallel conversions")
	flag.Parse()

	if *showVersion {
		fmt.Printf("flac2mp3 %s\n", version)
		os.Exit(0)
	}

	if *inputDir == "" {
		// Accept positional argument as input directory
		if flag.NArg() > 0 {
			*inputDir = flag.Arg(0)
		} else {
			fmt.Fprintln(os.Stderr, "Usage: flac2mp3 -input <directory> [-output <directory>] [-workers <n>]")
			fmt.Fprintln(os.Stderr, "       flac2mp3 <directory>")
			fmt.Fprintln(os.Stderr, "\nConverts FLAC files to MP3 VBR V0 using ffmpeg.")
			fmt.Fprintln(os.Stderr, "Requires ffmpeg with libmp3lame to be installed and in PATH.")
			flag.PrintDefaults()
			os.Exit(1)
		}
	}

	// Resolve absolute path for input
	absInput, err := filepath.Abs(*inputDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving input path: %v\n", err)
		os.Exit(1)
	}

	// Verify input directory exists
	info, err := os.Stat(absInput)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: %q is not a valid directory\n", absInput)
		os.Exit(1)
	}

	// Verify ffmpeg is available
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		fmt.Fprintln(os.Stderr, "Error: ffmpeg not found in PATH. Please install ffmpeg with libmp3lame support.")
		os.Exit(1)
	}

	// Set output directory
	absOutput := absInput + "-mp3"
	if *outputDir != "" {
		absOutput, err = filepath.Abs(*outputDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error resolving output path: %v\n", err)
			os.Exit(1)
		}
	}

	// Collect all FLAC files
	var flacFiles []string
	err = filepath.Walk(absInput, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.EqualFold(filepath.Ext(path), ".flac") {
			flacFiles = append(flacFiles, path)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning directory: %v\n", err)
		os.Exit(1)
	}

	if len(flacFiles) == 0 {
		fmt.Fprintln(os.Stderr, "No FLAC files found in the input directory.")
		os.Exit(1)
	}

	fmt.Printf("Found %d FLAC file(s) in %s\n", len(flacFiles), absInput)
	fmt.Printf("Output directory: %s\n", absOutput)
	fmt.Printf("Using %d worker(s)\n\n", *workers)

	// Process files with a worker pool
	jobs := make(chan string, len(flacFiles))
	var wg sync.WaitGroup

	var mu sync.Mutex
	var succeeded, failed int

	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for flacPath := range jobs {
				err := convertFile(flacPath, absInput, absOutput)
				mu.Lock()
				if err != nil {
					failed++
					fmt.Fprintf(os.Stderr, "FAIL: %s\n  %v\n", relPath(flacPath, absInput), err)
				} else {
					succeeded++
					fmt.Printf("OK:   %s\n", relPath(flacPath, absInput))
				}
				mu.Unlock()
			}
		}()
	}

	for _, f := range flacFiles {
		jobs <- f
	}
	close(jobs)
	wg.Wait()

	fmt.Printf("\nDone. %d succeeded, %d failed out of %d total.\n", succeeded, failed, len(flacFiles))
	if failed > 0 {
		os.Exit(1)
	}
}

func convertFile(flacPath, inputBase, outputBase string) error {
	// Compute relative path to preserve directory structure
	rel, err := filepath.Rel(inputBase, flacPath)
	if err != nil {
		return fmt.Errorf("computing relative path: %w", err)
	}

	// Remove "[FLAC]" or "[flac]" (case-insensitive) from directory names in the relative path
	rel = removeFlacTag(rel)

	// Change extension from .flac to .mp3
	mp3Rel := strings.TrimSuffix(rel, filepath.Ext(rel)) + ".mp3"
	mp3Path := filepath.Join(outputBase, mp3Rel)

	// Create output directory
	if err := os.MkdirAll(filepath.Dir(mp3Path), 0o755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Skip if output already exists
	if _, err := os.Stat(mp3Path); err == nil {
		return nil
	}

	// Build ffmpeg command:
	//   -i input.flac          : input file
	//   -map 0                 : map all streams (audio + attached pictures/album art)
	//   -map_metadata 0        : copy all metadata from input
	//   -codec:a libmp3lame    : use LAME MP3 encoder
	//   -q:a 0                 : VBR V0 (highest quality VBR, ~245 kbps)
	//   -id3v2_version 3       : write ID3v2.3 tags (best compatibility)
	//   -codec:v copy          : copy embedded cover art as-is
	//   -y                     : overwrite output without asking
	args := []string{
		"-i", flacPath,
		"-map", "0",
		"-map_metadata", "0",
		"-codec:a", "libmp3lame",
		"-q:a", "0",
		"-id3v2_version", "3",
		"-codec:v", "copy",
		"-y",
		mp3Path,
	}

	cmd := exec.Command("ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg: %w\n%s", err, string(output))
	}

	return nil
}

// removeFlacTag strips "[FLAC]", "[flac]", etc. from directory components,
// cleaning up any extra whitespace left behind.
func removeFlacTag(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for i, part := range parts {
		cleaned := strings.TrimSpace(regexpFlacTag.ReplaceAllString(part, ""))
		if cleaned != "" {
			parts[i] = cleaned
		}
	}
	return filepath.FromSlash(strings.Join(parts, "/"))
}

func relPath(path, base string) string {
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return path
	}
	return rel
}
