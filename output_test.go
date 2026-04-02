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

	if output.PR.Number != 42 {
		t.Errorf("expected PR number 42, got %d", output.PR.Number)
	}

	if len(output.Files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(output.Files))
	}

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

	readmeThread := readmeFile.Threads[0]
	if readmeThread.StartLine != nil {
		t.Errorf("expected nil start_line for README thread, got %v", readmeThread.StartLine)
	}
	if *readmeThread.EndLine != 3 {
		t.Errorf("expected end_line 3, got %v", readmeThread.EndLine)
	}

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
