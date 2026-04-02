# gh-reviews-info Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a `gh` CLI extension that fetches PR review comments with code context and outputs structured JSON grouped by file.

**Architecture:** Single Go package using `go-gh/v2` GraphQL client. Three source files: `main.go` (CLI entry + orchestration), `github.go` (GraphQL queries + response types), `output.go` (JSON output types + transformation). One test file for transformation logic.

**Tech Stack:** Go, `github.com/cli/go-gh/v2` (GraphQL client, repository detection, auth)

---

## File Structure

| File | Responsibility |
|------|---------------|
| `main.go` | CLI entry point, argument parsing, orchestration flow, error handling |
| `github.go` | GraphQL client wrapper, query functions (detect PR, fetch review threads, fetch general comments), GraphQL response types |
| `output.go` | JSON output types (`Output`, `PRInfo`, `FileComments`, `Thread`, `Comment`, `GeneralComment`), transformation function `buildOutput()` |
| `output_test.go` | Tests for `buildOutput()` transformation (grouping threads by file, handling empty data, sorting) |

---

### Task 1: Define output JSON types

**Files:**
- Create: `output.go`
- Modify: `main.go` (fix syntax error)

- [ ] **Step 0: Fix syntax error in `main.go`**

The existing `main.go` has a dangling `client.` on line 22 that prevents the package from compiling. Replace `main.go` with a minimal compilable stub:

```go
package main

func main() {
}
```

This will be fully rewritten in Task 3. For now we just need the package to compile so tests can run.

Run: `cd /Users/michalpiotrowski/Developer/gh-reviews-info && go build ./...`
Expected: Compiles without errors.

- [ ] **Step 1: Create `output.go` with JSON output types**

```go
package main

// Output is the top-level JSON structure.
type Output struct {
	PR              PRInfo           `json:"pr"`
	Files           []FileComments   `json:"files"`
	GeneralComments []GeneralComment `json:"general_comments"`
}

// PRInfo holds basic PR metadata.
type PRInfo struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	URL    string `json:"url"`
}

// FileComments groups review threads by file path.
type FileComments struct {
	Path    string   `json:"path"`
	Threads []Thread `json:"threads"`
}

// Thread represents a review thread on a specific code location.
type Thread struct {
	ID         string    `json:"id"`
	IsResolved bool      `json:"is_resolved"`
	IsOutdated bool      `json:"is_outdated"`
	StartLine  *int      `json:"start_line"`
	EndLine    *int      `json:"end_line"`
	DiffHunk   string    `json:"diff_hunk"`
	Comments   []Comment `json:"comments"`
}

// Comment is a single review comment within a thread.
type Comment struct {
	ID        string `json:"id"`
	Author    string `json:"author"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

// GeneralComment is a PR-level comment not attached to code.
type GeneralComment struct {
	ID        string `json:"id"`
	Author    string `json:"author"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/michalpiotrowski/Developer/gh-reviews-info && go build ./...`
Expected: Compiles without errors.

- [ ] **Step 3: Commit**

```bash
git add output.go
git commit -m "feat: define JSON output types for PR review comments"
```

---

### Task 2: Write transformation logic with tests

**Files:**
- Modify: `output.go` (add `buildOutput` function)
- Create: `output_test.go`

- [ ] **Step 1: Write the failing test in `output_test.go`**

```go
package main

import (
	"testing"
)

func TestBuildOutput_GroupsByFile(t *testing.T) {
	prInfo := PRInfo{Number: 42, Title: "Test PR", URL: "https://github.com/owner/repo/pull/42"}

	threads := []graphQLThread{
		{
			ID:         "PRRT_1",
			IsResolved: false,
			IsOutdated: false,
			Comments: graphQLThreadComments{
				Nodes: []graphQLComment{
					{
						ID:        "PRC_1",
						Author:    graphQLActor{Login: "reviewer1"},
						Body:      "Fix this",
						CreatedAt: "2026-03-15T10:00:00Z",
						DiffHunk:  "@@ -1,3 +1,5 @@",
						Path:      "src/main.go",
						StartLine: intPtr(10),
						Line:      intPtr(15),
					},
				},
			},
		},
		{
			ID:         "PRRT_2",
			IsResolved: true,
			IsOutdated: false,
			Comments: graphQLThreadComments{
				Nodes: []graphQLComment{
					{
						ID:        "PRC_2",
						Author:    graphQLActor{Login: "reviewer2"},
						Body:      "Looks good",
						CreatedAt: "2026-03-15T11:00:00Z",
						DiffHunk:  "@@ -5,3 +5,5 @@",
						Path:      "src/main.go",
						StartLine: intPtr(20),
						Line:      intPtr(25),
					},
				},
			},
		},
		{
			ID:         "PRRT_3",
			IsResolved: false,
			IsOutdated: true,
			Comments: graphQLThreadComments{
				Nodes: []graphQLComment{
					{
						ID:        "PRC_3",
						Author:    graphQLActor{Login: "reviewer1"},
						Body:      "Add docs",
						CreatedAt: "2026-03-15T12:00:00Z",
						DiffHunk:  "@@ -1,2 +1,4 @@",
						Path:      "README.md",
						StartLine: nil,
						Line:      intPtr(3),
					},
				},
			},
		},
	}

	generalComments := []graphQLIssueComment{
		{
			ID:        "IC_1",
			Author:    graphQLActor{Login: "reviewer1"},
			Body:      "LGTM overall",
			CreatedAt: "2026-03-15T13:00:00Z",
		},
	}

	output := buildOutput(prInfo, threads, generalComments)

	// Verify PR info
	if output.PR.Number != 42 {
		t.Errorf("expected PR number 42, got %d", output.PR.Number)
	}

	// Verify files grouping: 2 files (src/main.go, README.md)
	if len(output.Files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(output.Files))
	}

	// Find src/main.go — should have 2 threads
	var mainGoFile *FileComments
	var readmeFile *FileComments
	for i := range output.Files {
		switch output.Files[i].Path {
		case "src/main.go":
			mainGoFile = &output.Files[i]
		case "README.md":
			readmeFile = &output.Files[i]
		}
	}

	if mainGoFile == nil {
		t.Fatal("expected src/main.go in files")
	}
	if len(mainGoFile.Threads) != 2 {
		t.Errorf("expected 2 threads for src/main.go, got %d", len(mainGoFile.Threads))
	}

	if readmeFile == nil {
		t.Fatal("expected README.md in files")
	}
	if len(readmeFile.Threads) != 1 {
		t.Errorf("expected 1 thread for README.md, got %d", len(readmeFile.Threads))
	}

	// Verify thread details
	thread := mainGoFile.Threads[0]
	if thread.ID != "PRRT_1" {
		t.Errorf("expected thread ID PRRT_1, got %s", thread.ID)
	}
	if thread.IsResolved != false {
		t.Error("expected thread to not be resolved")
	}
	if *thread.StartLine != 10 || *thread.EndLine != 15 {
		t.Errorf("expected lines 10-15, got %v-%v", thread.StartLine, thread.EndLine)
	}
	if thread.DiffHunk != "@@ -1,3 +1,5 @@" {
		t.Errorf("unexpected diff hunk: %s", thread.DiffHunk)
	}
	if len(thread.Comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(thread.Comments))
	}
	if thread.Comments[0].Author != "reviewer1" {
		t.Errorf("expected author reviewer1, got %s", thread.Comments[0].Author)
	}

	// Verify README thread has nil start_line → nil in output
	readmeThread := readmeFile.Threads[0]
	if readmeThread.StartLine != nil {
		t.Errorf("expected nil start_line for README thread, got %v", readmeThread.StartLine)
	}
	if *readmeThread.EndLine != 3 {
		t.Errorf("expected end_line 3, got %v", readmeThread.EndLine)
	}

	// Verify general comments
	if len(output.GeneralComments) != 1 {
		t.Fatalf("expected 1 general comment, got %d", len(output.GeneralComments))
	}
	if output.GeneralComments[0].Author != "reviewer1" {
		t.Errorf("expected author reviewer1, got %s", output.GeneralComments[0].Author)
	}
}

func TestBuildOutput_EmptyData(t *testing.T) {
	prInfo := PRInfo{Number: 1, Title: "Empty", URL: "https://example.com/1"}
	output := buildOutput(prInfo, nil, nil)

	if len(output.Files) != 0 {
		t.Errorf("expected 0 files, got %d", len(output.Files))
	}
	if len(output.GeneralComments) != 0 {
		t.Errorf("expected 0 general comments, got %d", len(output.GeneralComments))
	}
}

func TestBuildOutput_ThreadWithReplies(t *testing.T) {
	prInfo := PRInfo{Number: 10, Title: "Replies", URL: "https://example.com/10"}

	threads := []graphQLThread{
		{
			ID:         "PRRT_10",
			IsResolved: false,
			IsOutdated: false,
			Comments: graphQLThreadComments{
				Nodes: []graphQLComment{
					{
						ID:        "PRC_10",
						Author:    graphQLActor{Login: "reviewer"},
						Body:      "Please fix",
						CreatedAt: "2026-03-15T10:00:00Z",
						DiffHunk:  "@@ -1,3 +1,5 @@",
						Path:      "app.go",
						StartLine: intPtr(1),
						Line:      intPtr(3),
					},
					{
						ID:        "PRC_11",
						Author:    graphQLActor{Login: "author"},
						Body:      "Done!",
						CreatedAt: "2026-03-15T11:00:00Z",
						DiffHunk:  "@@ -1,3 +1,5 @@",
						Path:      "app.go",
						StartLine: intPtr(1),
						Line:      intPtr(3),
					},
				},
			},
		},
	}

	output := buildOutput(prInfo, threads, nil)

	if len(output.Files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(output.Files))
	}
	if len(output.Files[0].Threads) != 1 {
		t.Fatalf("expected 1 thread, got %d", len(output.Files[0].Threads))
	}
	if len(output.Files[0].Threads[0].Comments) != 2 {
		t.Fatalf("expected 2 comments in thread, got %d", len(output.Files[0].Threads[0].Comments))
	}
	if output.Files[0].Threads[0].Comments[0].Body != "Please fix" {
		t.Error("expected first comment to be 'Please fix'")
	}
	if output.Files[0].Threads[0].Comments[1].Body != "Done!" {
		t.Error("expected second comment to be 'Done!'")
	}
}

func intPtr(i int) *int {
	return &i
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `cd /Users/michalpiotrowski/Developer/gh-reviews-info && go test ./... -v -run TestBuild`
Expected: FAIL — `graphQLThread` type not defined, `buildOutput` function not defined

- [ ] **Step 3: Define GraphQL response types in `github.go` and implement `buildOutput` in `output.go`**

Create `github.go`:

```go
package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

// GraphQL response types

type graphQLActor struct {
	Login string `json:"login"`
}

type graphQLComment struct {
	ID        string       `json:"id"`
	Author    graphQLActor `json:"author"`
	Body      string       `json:"body"`
	CreatedAt string       `json:"createdAt"`
	DiffHunk  string       `json:"diffHunk"`
	Path      string       `json:"path"`
	StartLine *int         `json:"startLine"`
	Line      *int         `json:"line"`
}

type graphQLThreadComments struct {
	Nodes []graphQLComment `json:"nodes"`
}

type graphQLThread struct {
	ID         string                `json:"id"`
	IsResolved bool                  `json:"isResolved"`
	IsOutdated bool                  `json:"isOutdated"`
	Comments   graphQLThreadComments `json:"comments"`
}

type graphQLPageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type graphQLReviewThreads struct {
	PageInfo graphQLPageInfo `json:"pageInfo"`
	Nodes    []graphQLThread `json:"nodes"`
}

type graphQLIssueComment struct {
	ID        string       `json:"id"`
	Author    graphQLActor `json:"author"`
	Body      string       `json:"body"`
	CreatedAt string       `json:"createdAt"`
}

type graphQLIssueComments struct {
	PageInfo graphQLPageInfo       `json:"pageInfo"`
	Nodes    []graphQLIssueComment `json:"nodes"`
}

// detectRepo returns the current repository from git remotes.
func detectRepo() (repository.Repository, error) {
	return repository.Current()
}

// detectCurrentBranch returns the current git branch name.
func detectCurrentBranch() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("failed to detect current branch: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// detectPRNumber finds the PR number for the given branch.
func detectPRNumber(client *api.GraphQLClient, owner, repo, branch string) (int, error) {
	var response struct {
		Repository struct {
			PullRequests struct {
				Nodes []struct {
					Number int `json:"number"`
				} `json:"nodes"`
			} `json:"pullRequests"`
		} `json:"repository"`
	}

	query := `query($owner: String!, $repo: String!, $branch: String!) {
		repository(owner: $owner, name: $repo) {
			pullRequests(headRefName: $branch, first: 1, states: [OPEN, CLOSED, MERGED], orderBy: {field: UPDATED_AT, direction: DESC}) {
				nodes { number }
			}
		}
	}`

	variables := map[string]interface{}{
		"owner":  owner,
		"repo":   repo,
		"branch": branch,
	}

	err := client.Do(query, variables, &response)
	if err != nil {
		return 0, fmt.Errorf("failed to query PRs for branch %q: %w", branch, err)
	}

	if len(response.Repository.PullRequests.Nodes) == 0 {
		return 0, fmt.Errorf("no pull request found for branch %q", branch)
	}

	return response.Repository.PullRequests.Nodes[0].Number, nil
}

// fetchReviewThreads fetches all review threads with pagination.
func fetchReviewThreads(client *api.GraphQLClient, owner, repo string, prNumber int) (PRInfo, []graphQLThread, error) {
	query := `query($owner: String!, $repo: String!, $number: Int!, $cursor: String) {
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
	}`

	var allThreads []graphQLThread
	var prInfo PRInfo
	var cursor *string

	for {
		variables := map[string]interface{}{
			"owner":  owner,
			"repo":   repo,
			"number": prNumber,
		}
		if cursor != nil {
			variables["cursor"] = *cursor
		}

		var response struct {
			Repository struct {
				PullRequest struct {
					Title         string               `json:"title"`
					URL           string               `json:"url"`
					ReviewThreads graphQLReviewThreads  `json:"reviewThreads"`
				} `json:"pullRequest"`
			} `json:"repository"`
		}

		err := client.Do(query, variables, &response)
		if err != nil {
			return PRInfo{}, nil, fmt.Errorf("failed to fetch review threads: %w", err)
		}

		pr := response.Repository.PullRequest
		prInfo = PRInfo{
			Number: prNumber,
			Title:  pr.Title,
			URL:    pr.URL,
		}

		allThreads = append(allThreads, pr.ReviewThreads.Nodes...)

		if !pr.ReviewThreads.PageInfo.HasNextPage {
			break
		}
		cursor = &pr.ReviewThreads.PageInfo.EndCursor
	}

	return prInfo, allThreads, nil
}

// fetchGeneralComments fetches all PR-level comments with pagination.
func fetchGeneralComments(client *api.GraphQLClient, owner, repo string, prNumber int) ([]graphQLIssueComment, error) {
	query := `query($owner: String!, $repo: String!, $number: Int!, $cursor: String) {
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
	}`

	var allComments []graphQLIssueComment
	var cursor *string

	for {
		variables := map[string]interface{}{
			"owner":  owner,
			"repo":   repo,
			"number": prNumber,
		}
		if cursor != nil {
			variables["cursor"] = *cursor
		}

		var response struct {
			Repository struct {
				PullRequest struct {
					Comments graphQLIssueComments `json:"comments"`
				} `json:"pullRequest"`
			} `json:"repository"`
		}

		err := client.Do(query, variables, &response)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch general comments: %w", err)
		}

		allComments = append(allComments, response.Repository.PullRequest.Comments.Nodes...)

		if !response.Repository.PullRequest.Comments.PageInfo.HasNextPage {
			break
		}
		cursor = &response.Repository.PullRequest.Comments.PageInfo.EndCursor
	}

	return allComments, nil
}

// parsePRNumber parses a PR number from a string argument.
func parsePRNumber(arg string) (int, error) {
	n, err := strconv.Atoi(arg)
	if err != nil {
		return 0, fmt.Errorf("invalid PR number: %q", arg)
	}
	if n <= 0 {
		return 0, fmt.Errorf("PR number must be positive, got %d", n)
	}
	return n, nil
}
```

Add `buildOutput` to `output.go`:

```go
// buildOutput transforms GraphQL response data into the output JSON structure.
func buildOutput(prInfo PRInfo, threads []graphQLThread, generalComments []graphQLIssueComment) Output {
	// Group threads by file path (preserving order of first occurrence)
	fileOrder := []string{}
	fileMap := map[string][]Thread{}

	for _, t := range threads {
		// Extract file path from the first comment in the thread
		var path string
		if len(t.Comments.Nodes) > 0 {
			path = t.Comments.Nodes[0].Path
		}

		thread := Thread{
			ID:         t.ID,
			IsResolved: t.IsResolved,
			IsOutdated: t.IsOutdated,
			DiffHunk:   "",
			Comments:   make([]Comment, 0, len(t.Comments.Nodes)),
		}

		// Use first comment for diff hunk and line info
		if len(t.Comments.Nodes) > 0 {
			first := t.Comments.Nodes[0]
			thread.DiffHunk = first.DiffHunk
			thread.StartLine = first.StartLine
			thread.EndLine = first.Line
		}

		for _, c := range t.Comments.Nodes {
			thread.Comments = append(thread.Comments, Comment{
				ID:        c.ID,
				Author:    c.Author.Login,
				Body:      c.Body,
				CreatedAt: c.CreatedAt,
			})
		}

		if _, exists := fileMap[path]; !exists {
			fileOrder = append(fileOrder, path)
		}
		fileMap[path] = append(fileMap[path], thread)
	}

	files := make([]FileComments, 0, len(fileOrder))
	for _, path := range fileOrder {
		files = append(files, FileComments{
			Path:    path,
			Threads: fileMap[path],
		})
	}

	gc := make([]GeneralComment, 0, len(generalComments))
	for _, c := range generalComments {
		gc = append(gc, GeneralComment{
			ID:        c.ID,
			Author:    c.Author.Login,
			Body:      c.Body,
			CreatedAt: c.CreatedAt,
		})
	}

	return Output{
		PR:              prInfo,
		Files:           files,
		GeneralComments: gc,
	}
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `cd /Users/michalpiotrowski/Developer/gh-reviews-info && go test ./... -v -run TestBuild`
Expected: PASS — all 3 tests pass

- [ ] **Step 5: Commit**

```bash
git add github.go output.go output_test.go
git commit -m "feat: add GraphQL types, queries, and output transformation with tests"
```

---

### Task 3: Wire up main.go

**Files:**
- Modify: `main.go`

- [ ] **Step 1: Rewrite `main.go` with CLI orchestration**

Replace the entire contents of `main.go` with:

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cli/go-gh/v2/pkg/api"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Detect repository
	repo, err := detectRepo()
	if err != nil {
		return fmt.Errorf("could not detect repository: %w\nMake sure you are in a git repository with a GitHub remote", err)
	}
	owner := repo.Owner()
	repoName := repo.Name()

	// Create GraphQL client
	client, err := api.DefaultGraphQLClient()
	if err != nil {
		return fmt.Errorf("failed to create GraphQL client: %w\nTry running: gh auth login", err)
	}

	// Determine PR number
	var prNumber int
	if len(os.Args) > 1 {
		prNumber, err = parsePRNumber(os.Args[1])
		if err != nil {
			return err
		}
	} else {
		branch, err := detectCurrentBranch()
		if err != nil {
			return err
		}
		prNumber, err = detectPRNumber(client, owner, repoName, branch)
		if err != nil {
			return err
		}
	}

	// Fetch data
	prInfo, threads, err := fetchReviewThreads(client, owner, repoName, prNumber)
	if err != nil {
		return err
	}

	generalComments, err := fetchGeneralComments(client, owner, repoName, prNumber)
	if err != nil {
		return err
	}

	// Build and output JSON
	output := buildOutput(prInfo, threads, generalComments)

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/michalpiotrowski/Developer/gh-reviews-info && go build -o gh-reviews-info .`
Expected: Compiles without errors, binary `gh-reviews-info` created

- [ ] **Step 3: Run all tests**

Run: `cd /Users/michalpiotrowski/Developer/gh-reviews-info && go test ./... -v`
Expected: All tests pass

- [ ] **Step 4: Commit**

```bash
git add main.go
git commit -m "feat: wire up CLI entry point with argument parsing and orchestration"
```

---

### Task 4: Manual integration test

**Files:** None (testing only)

- [ ] **Step 1: Test with explicit PR number against a real repo**

Run from a repo with a known PR:
```bash
cd /Users/michalpiotrowski/Developer/gh-reviews-info && go run . 1 2>&1 | head -50
```

If the current repo has no PRs, test against another repo by temporarily changing directory to one that does, or use this repo's own PR if one exists. Alternatively, test error handling:

```bash
cd /Users/michalpiotrowski/Developer/gh-reviews-info && go run . 999999 2>&1
```
Expected: Error message about PR not found or valid JSON output.

- [ ] **Step 2: Test automatic branch detection (no argument)**

```bash
cd /Users/michalpiotrowski/Developer/gh-reviews-info && go run . 2>&1
```
Expected: Either valid JSON (if current branch has a PR) or error message about no PR found.

- [ ] **Step 3: Verify JSON output is valid**

If previous step produced JSON:
```bash
cd /Users/michalpiotrowski/Developer/gh-reviews-info && go run . [PR_NUMBER] | jq .
```
Expected: Pretty-printed valid JSON matching the spec schema.

- [ ] **Step 4: Build final binary**

```bash
cd /Users/michalpiotrowski/Developer/gh-reviews-info && go build -o gh-reviews-info .
```
Expected: Binary created successfully.

---

### Task 5: Clean up and final commit

**Files:**
- Modify: `main.go` (remove old boilerplate comments if any remain)

- [ ] **Step 1: Remove the example comment from main.go if present**

Check if the `// For more examples...` comment still exists and remove it if so.

- [ ] **Step 2: Run final test suite**

```bash
cd /Users/michalpiotrowski/Developer/gh-reviews-info && go test ./... -v && go vet ./...
```
Expected: All tests pass, no vet warnings.

- [ ] **Step 3: Final commit**

```bash
git add -A
git commit -m "chore: clean up boilerplate, finalize v1"
```
