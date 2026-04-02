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
