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
	owner := repo.Owner
	repoName := repo.Name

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
