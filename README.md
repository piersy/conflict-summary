# conflict-summary

A command-line tool that generates markdown summaries of git merge conflicts. Useful for reviewing conflicts at a glance or sharing conflict details with others.

## Installation

```bash
go install github.com/piersy/conflict-summary@latest
```

Or build from source:

```bash
git clone https://github.com/piersy/conflict-summary.git
cd conflict-summary
go build
```

## Usage

```
conflict-summary [options] <path>
```

### Arguments

- `path` - Path to a git repository directory or a specific file

### Options

- `-c`, `--context` - Number of context lines before and after each conflict (default: 5)

### Examples

Summarize all conflicts in the current repository:

```bash
conflict-summary .
```

Summarize conflicts in a specific file:

```bash
conflict-summary path/to/conflicted-file.go
```

Summarize conflicts with more context:

```bash
conflict-summary -c 10 .
```

## Output

The tool outputs markdown-formatted conflict summaries. Each conflicted file appears as a section with the conflict markers and surrounding context in a code block:

```markdown
## /path/to/file.go

` ` `
func example() {
<<<<<<< HEAD
    return "current branch"
=======
    return "incoming branch"
>>>>>>> feature-branch
}
` ` `
```

If multiple conflicts exist in a file, they are separated by a divider line. If conflicts overlap or are adjacent (based on context lines), they are merged into a single block.

## Behavior

- Exits silently with code 0 if no conflicts are found
- Outputs warnings to stderr for files that cannot be parsed
- Requires the path to be within a git repository
