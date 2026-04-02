# gh reviews-info

A [GitHub CLI](https://cli.github.com/) extension that fetches pull request review comments and outputs them as structured JSON. Useful for piping PR feedback into other tools, scripts, or AI assistants.

## Features

- **Auto-detect PR** from the current Git branch, or specify a PR number explicitly
- **Review threads** grouped by file path, with diff context, line ranges, and resolved/outdated status
- **General comments** (PR-level, not attached to code) included separately
- **Nested replies** within threads are preserved
- **Pagination** handled automatically for large PRs

## Installation

Make sure you have the [GitHub CLI](https://cli.github.com/) installed and authenticated:

```bash
gh auth login
```

Then install the extension:

```bash
gh extension install michalpiotrowskipragmago/gh-reviews-info
```

### Build from source

Requires [Go](https://go.dev/) 1.25.4+.

```bash
git clone https://github.com/michalpiotrowskipragmago/gh-reviews-info.git
cd gh-reviews-info
go build
```

Then either add the directory to your `PATH` or install it as a local extension:

```bash
gh extension install .
```

## Usage

Run from inside a Git repository with a GitHub remote:

```bash
# Auto-detect PR from current branch
gh reviews-info

# Specify PR number
gh reviews-info 42
```

## Output format

The output is pretty-printed JSON:

```json
{
  "pr": {
    "number": 42,
    "title": "Add user authentication",
    "url": "https://github.com/owner/repo/pull/42"
  },
  "files": [
    {
      "path": "src/auth.go",
      "threads": [
        {
          "id": "PRRT_abc123",
          "is_resolved": false,
          "is_outdated": false,
          "start_line": 10,
          "end_line": 15,
          "diff_hunk": "@@ -8,6 +8,12 @@ func Login() {\n+    token := generateToken()",
          "comments": [
            {
              "id": "PRRC_xyz789",
              "author": "reviewer",
              "body": "Should we validate the token here?",
              "created_at": "2026-03-15T10:30:00Z"
            }
          ]
        }
      ]
    }
  ],
  "general_comments": [
    {
      "id": "IC_def456",
      "author": "reviewer",
      "body": "Looks good overall, just a few minor things.",
      "created_at": "2026-03-15T09:00:00Z"
    }
  ]
}
```

## Examples

Pipe review comments into `jq` to extract unresolved threads:

```bash
gh reviews-info 42 | jq '.files[].threads[] | select(.is_resolved == false)'
```

Get a summary of files with review comments:

```bash
gh reviews-info | jq '[.files[].path]'
```

Count total review threads:

```bash
gh reviews-info | jq '[.files[].threads[]] | length'
```

## Running tests

```bash
go test ./...
```

## License

See [LICENSE](LICENSE) for details.
