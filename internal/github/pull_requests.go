package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kenyounot123/prq/internal/app"
)

func (c *Client) ListOpenPullRequests(
	ctx context.Context,
	organization string,
	repositories []string,
) ([]app.PullRequest, error) {
	selection, err := app.NormalizeSelection(organization, repositories)
	if err != nil {
		return nil, fmt.Errorf("list open pull requests: validate selection: %w", err)
	}

	viewer, err := c.CurrentViewer(ctx)
	if err != nil {
		return nil, fmt.Errorf("list open pull requests: %w", err)
	}

	allowedRepositories := make(map[string]struct{}, len(selection.Repositories))
	for _, repository := range selection.Repositories {
		allowedRepositories[strings.ToLower(repository)] = struct{}{}
	}

	searchQuery := fmt.Sprintf(
		"is:pr is:open author:%s org:%s",
		viewer,
		selection.Organization,
	)
	var pullRequests []app.PullRequest
	cursor := ""

	for {
		args := []string{
			"api",
			"graphql",
			"--hostname",
			"github.com",
			"-f",
			"query=" + openPullRequestsQuery,
			"-f",
			"search=" + searchQuery,
		}
		if cursor != "" {
			args = append(args, "-f", "cursor="+cursor)
		}

		output, err := c.runner.Run(ctx, args...)
		if err != nil {
			return nil, fmt.Errorf("list open pull requests: %w", err)
		}

		var response graphQLResponse[struct {
			Search struct {
				Nodes    []pullRequestNode `json:"nodes"`
				PageInfo pageInfo          `json:"pageInfo"`
			} `json:"search"`
		}]
		if err := decodeGraphQLResponse(output, "list open pull requests", &response); err != nil {
			return nil, err
		}

		for _, node := range response.Data.Search.Nodes {
			if _, allowed := allowedRepositories[strings.ToLower(node.Repository.NameWithOwner)]; !allowed {
				continue
			}
			pullRequest, err := normalizePullRequest(node)
			if err != nil {
				return nil, err
			}
			pullRequests = append(pullRequests, pullRequest)
		}

		nextCursor, done, err := advanceCursor(response.Data.Search.PageInfo)
		if err != nil {
			return nil, fmt.Errorf("list open pull requests: %w", err)
		}
		if done {
			return pullRequests, nil
		}
		cursor = nextCursor
	}
}

type pullRequestNode struct {
	ID                string `json:"id"`
	Number            int    `json:"number"`
	Title             string `json:"title"`
	Body              string `json:"body"`
	URL               string `json:"url"`
	IsDraft           bool   `json:"isDraft"`
	HeadRefName       string `json:"headRefName"`
	CreatedAt         string `json:"createdAt"`
	UpdatedAt         string `json:"updatedAt"`
	ReviewDecision    string `json:"reviewDecision"`
	StatusCheckRollup struct {
		State    string `json:"state"`
		Contexts struct {
			Nodes []statusCheckNode `json:"nodes"`
		} `json:"contexts"`
	} `json:"statusCheckRollup"`
	Repository struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
}

type statusCheckNode struct {
	Typename   string `json:"__typename"`
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
	Context    string `json:"context"`
	State      string `json:"state"`
}

func normalizePullRequest(node pullRequestNode) (app.PullRequest, error) {
	createdAt, err := time.Parse(time.RFC3339, node.CreatedAt)
	if err != nil {
		return app.PullRequest{}, fmt.Errorf("list open pull requests: parse created timestamp: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339, node.UpdatedAt)
	if err != nil {
		return app.PullRequest{}, fmt.Errorf("list open pull requests: parse updated timestamp: %w", err)
	}

	failingChecks, checksTotal := normalizeCheckContexts(node.StatusCheckRollup.Contexts.Nodes)
	return app.PullRequest{
		ID:            node.ID,
		Repository:    node.Repository.NameWithOwner,
		Number:        node.Number,
		Title:         node.Title,
		Body:          node.Body,
		URL:           node.URL,
		Draft:         node.IsDraft,
		Branch:        node.HeadRefName,
		CreatedAt:     createdAt,
		UpdatedAt:     updatedAt,
		Review:        app.ReviewStateFromGitHub(node.ReviewDecision),
		Checks:        app.CheckStateFromGitHub(node.StatusCheckRollup.State),
		FailingChecks: failingChecks,
		ChecksTotal:   checksTotal,
	}, nil
}

func normalizeCheckContexts(nodes []statusCheckNode) ([]string, int) {
	if len(nodes) == 0 {
		return nil, 0
	}
	seen := make(map[string]struct{})
	var failing []string
	for _, node := range nodes {
		name := node.Name
		failed := checkRunFailing(node.Conclusion)
		if node.Typename == "StatusContext" || name == "" {
			name = node.Context
			failed = node.State == "FAILURE" || node.State == "ERROR"
		}
		if !failed || name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		failing = append(failing, name)
	}
	return failing, len(nodes)
}

func checkRunFailing(conclusion string) bool {
	switch conclusion {
	case "FAILURE", "TIMED_OUT", "ACTION_REQUIRED", "STARTUP_FAILURE":
		return true
	default:
		return false
	}
}
