package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	ConflictStart  = "<<<<<<<"
	ConflictMiddle = "======="
	ConflictEnd    = ">>>>>>>"
)

// ConflictSection represents a single conflict within a file
type ConflictSection struct {
	StartLine int      // Line where <<<<<<< starts (1-indexed)
	EndLine   int      // Line where >>>>>>> ends (1-indexed)
	Content   []string // Full conflict content including markers
}

// FileConflicts represents all conflicts in a single file
type FileConflicts struct {
	Path      string
	Conflicts []ConflictSection
}

// GetConflictedFiles returns a list of conflicted files in the repository.
// If filterPath is provided, only files matching or under that path are returned.
func GetConflictedFiles(repoPath string, filterPath string) ([]string, error) {
	// Find the git repository root
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %w", err)
	}
	gitRoot := strings.TrimSpace(string(output))

	// Get conflicted files
	cmd = exec.Command("git", "diff", "--name-only", "--diff-filter=U")
	cmd.Dir = gitRoot
	output, err = cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get conflicted files: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string

	for _, line := range lines {
		if line == "" {
			continue
		}
		fullPath := filepath.Join(gitRoot, line)

		// Apply filter if specified
		if filterPath != "" {
			absFilter, err := filepath.Abs(filterPath)
			if err != nil {
				continue
			}
			absFile, err := filepath.Abs(fullPath)
			if err != nil {
				continue
			}

			// Check if the file matches or is under the filter path
			if absFile != absFilter && !strings.HasPrefix(absFile, absFilter+string(filepath.Separator)) {
				continue
			}
		}

		files = append(files, fullPath)
	}

	return files, nil
}

// ParseConflicts finds all conflict sections in a file
func ParseConflicts(filepath string) ([]ConflictSection, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var conflicts []ConflictSection
	var currentConflict *ConflictSection

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if strings.HasPrefix(line, ConflictStart) {
			currentConflict = &ConflictSection{
				StartLine: lineNum,
				Content:   []string{line},
			}
		} else if currentConflict != nil {
			currentConflict.Content = append(currentConflict.Content, line)
			if strings.HasPrefix(line, ConflictEnd) {
				currentConflict.EndLine = lineNum
				conflicts = append(conflicts, *currentConflict)
				currentConflict = nil
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return conflicts, nil
}

// ExtractWithContext returns conflict content with surrounding context lines
func ExtractWithContext(filePath string, conflicts []ConflictSection, contextLines int) ([]string, error) {
	// Read all lines from file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var allLines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		allLines = append(allLines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	totalLines := len(allLines)
	var result []string

	for i, conflict := range conflicts {
		// Calculate context boundaries (convert to 0-indexed)
		startIdx := conflict.StartLine - 1 - contextLines
		if startIdx < 0 {
			startIdx = 0
		}
		endIdx := conflict.EndLine - 1 + contextLines
		if endIdx >= totalLines {
			endIdx = totalLines - 1
		}

		// Check for overlap with previous conflict's context
		if i > 0 {
			prevEndWithContext := conflicts[i-1].EndLine - 1 + contextLines
			if startIdx <= prevEndWithContext {
				// Overlapping - just continue from where we left off
				startIdx = conflicts[i-1].EndLine
			}
		}

		// Add lines with context
		for j := startIdx; j <= endIdx; j++ {
			result = append(result, allLines[j])
		}

		// Add separator between conflicts if not the last one
		if i < len(conflicts)-1 {
			result = append(result, "")
			result = append(result, "-----------------------------------------------------------------------------------")
			result = append(result, "")
		}
	}

	return result, nil
}

// FormatMarkdown generates the final markdown output
func FormatMarkdown(files []FileConflicts, contextLines int) string {
	var sb strings.Builder

	for i, fc := range files {
		// Add file header
		sb.WriteString("## ")
		sb.WriteString(fc.Path)
		sb.WriteString("\n\n")

		// Extract content with context
		content, err := ExtractWithContext(fc.Path, fc.Conflicts, contextLines)
		if err != nil {
			sb.WriteString("Error reading file: ")
			sb.WriteString(err.Error())
			sb.WriteString("\n")
		} else {
			sb.WriteString("```\n")
			for _, line := range content {
				sb.WriteString(line)
				sb.WriteString("\n")
			}
			sb.WriteString("```\n")
		}

		// Add blank line between files
		if i < len(files)-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// ProcessPath processes a file or directory and returns all file conflicts
func ProcessPath(path string, contextLines int) ([]FileConflicts, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	var repoPath string
	var filterPath string

	if info.IsDir() {
		repoPath = path
		filterPath = path
	} else {
		repoPath = filepath.Dir(path)
		filterPath = path
	}

	// Get conflicted files
	conflictedFiles, err := GetConflictedFiles(repoPath, filterPath)
	if err != nil {
		return nil, err
	}

	var result []FileConflicts

	for _, filePath := range conflictedFiles {
		conflicts, err := ParseConflicts(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not parse %s: %v\n", filePath, err)
			continue
		}

		if len(conflicts) > 0 {
			result = append(result, FileConflicts{
				Path:      filePath,
				Conflicts: conflicts,
			})
		}
	}

	return result, nil
}
