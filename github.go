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
					ReviewThreads graphQLReviewThreads `json:"reviewThreads"`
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
