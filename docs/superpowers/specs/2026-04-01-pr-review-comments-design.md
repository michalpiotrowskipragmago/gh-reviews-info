# gh-reviews-info: PR Review Comments Extension Design

## Problem

We need a `gh` CLI extension that fetches PR review comments with their code context and outputs structured JSON for further processing. The tool should detect the PR from the current branch automatically or accept a PR number as an argument.

## Approach

Use GitHub's GraphQL API to fetch review threads (with comments, diff hunks, file paths) and general PR comments in minimal requests. Output a JSON structure grouped by file.

## Input

- **Automatic PR detection**: When no argument is provided, detect PR from the current Git branch (via `go-gh` repository helpers and GraphQL query for the branch's associated PR).
- **Explicit PR number**: `gh reviews-info 123` — uses the given PR number directly.
- **Repository detection**: Derived from the current Git remote via `go-gh`'s `repository.Current()`.

## Output Format: JSON

```json
{
  "pr": {
    "number": 42,
    "title": "Add feature X",
    "url": "https://github.com/owner/repo/pull/42"
  },
  "files": [
    {
      "path": "src/main.go",
      "threads": [
        {
          "id": "PRRT_123",
          "is_resolved": false,
          "is_outdated": false,
          "start_line": 10,
          "end_line": 15,
          "diff_hunk": "@@ -8,6 +8,12 @@ func main() {\n ...",
          "comments": [
            {
              "id": "PRC_1",
              "author": "reviewer1",
              "body": "This should handle the error",
              "created_at": "2026-03-15T10:00:00Z"
            },
            {
              "id": "PRC_2",
              "author": "author1",
              "body": "Fixed, thanks!",
              "created_at": "2026-03-15T11:00:00Z"
            }
          ]
        }
      ]
    }
  ],
  "general_comments": [
    {
      "id": "IC_1",
      "author": "reviewer1",
      "body": "LGTM overall",
      "created_at": "2026-03-15T12:00:00Z"
    }
  ]
}
```

### Field descriptions

- `pr`: Basic PR metadata (number, title, URL).
- `files`: Array of files that have review threads. Each file contains:
  - `path`: File path relative to repo root.
  - `threads`: Array of review threads on that file. Each thread contains:
    - `id`: Thread node ID.
    - `is_resolved`: Whether the thread has been marked as resolved.
    - `is_outdated`: Whether the thread refers to outdated code (old diff).
    - `start_line`, `end_line`: Line range the thread refers to (nullable if not available).
    - `diff_hunk`: The diff hunk context for the first comment in the thread.
    - `comments`: Ordered array of comments in the thread (first is the original, rest are replies).
- `general_comments`: PR-level comments not attached to specific code (issue comments).

## Architecture

Single-package Go application (`main.go`) with a linear flow:

1. **Parse arguments** — `os.Args` for optional PR number.
2. **Detect repository** — `go-gh` `repository.Current()`.
3. **Detect PR** — If no number given, resolve current branch name via `git rev-parse --abbrev-ref HEAD`, then query GraphQL for the PR associated with that branch:
   ```graphql
   query($owner: String!, $repo: String!, $branch: String!) {
     repository(owner: $owner, name: $repo) {
       pullRequests(headRefName: $branch, first: 1, states: [OPEN, CLOSED, MERGED]) {
         nodes { number }
       }
     }
   }
   ```
4. **Fetch review threads** — Single GraphQL query with cursor-based pagination fetching `pullRequest.reviewThreads` with nested comments.
5. **Fetch general comments** — GraphQL query for `pullRequest.comments` (issue comments).
6. **Build output structure** — Group threads by file path, map to JSON types.
7. **Output** — `json.MarshalIndent` to stdout.

### GraphQL Queries

**Review threads query:**
```graphql
query($owner: String!, $repo: String!, $number: Int!, $cursor: String) {
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $number) {
      title
      url
      reviewThreads(first: 100, after: $cursor) {
        pageInfo { hasNextPage endCursor }
        nodes {
          id
          isResolved
          isOutdated
          comments(first: 100) {
            nodes {
              id
              author { login }
              body
              createdAt
              diffHunk
              path
              startLine
              line
            }
          }
        }
      }
    }
  }
}
```

**General comments query:**
```graphql
query($owner: String!, $repo: String!, $number: Int!, $cursor: String) {
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $number) {
      comments(first: 100, after: $cursor) {
        pageInfo { hasNextPage endCursor }
        nodes {
          id
          author { login }
          body
          createdAt
        }
      }
    }
  }
}
```

### Dependencies

- `github.com/cli/go-gh/v2` (already present) — provides GraphQL client, repository detection, auth.
- No additional dependencies needed.

## Error Handling

- **No PR found on current branch**: Print descriptive error to stderr, exit code 1.
- **PR has no comments**: Output valid JSON with empty `files` and `general_comments` arrays.
- **Pagination**: Cursor-based loop, 100 items per page, until `hasNextPage` is false.
- **Thread comment limit (v1)**: Comments within a review thread are fetched with `first: 100` without inner pagination. Threads with 100+ replies will be truncated. Acceptable for v1.
- **Auth errors**: Catch and suggest `gh auth login`.
- **Network/API errors**: Print error to stderr, exit code 1.

## Testing

- Manual testing against real PRs with `go run . [PR_NUMBER]`.
- Verify JSON output with `jq`.
