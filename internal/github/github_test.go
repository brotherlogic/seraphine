package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type mockHTTPClient struct {
	doFunc func(req *http.Request) (*http.Response, error)
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.doFunc(req)
}

func TestListRepositoryInvitations_Success(t *testing.T) {
	mockJSON := `[
		{
			"id": 12345,
			"repository": {
				"id": 67890,
				"name": "test-repo",
				"full_name": "owner/test-repo",
				"owner": {
					"login": "owner"
				}
			}
		}
	]`

	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Errorf("expected GET request, got %s", req.Method)
			}
			if req.URL.Path != "/user/repository_invitations" {
				t.Errorf("expected path /user/repository_invitations, got %s", req.URL.Path)
			}
			if req.Header.Get("Authorization") != "Bearer test-token" {
				t.Errorf("expected Authorization Bearer test-token, got %s", req.Header.Get("Authorization"))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(mockJSON)),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	invitations, err := client.ListRepositoryInvitations(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(invitations) != 1 {
		t.Fatalf("expected 1 invitation, got %d", len(invitations))
	}
	if invitations[0].ID != 12345 {
		t.Errorf("expected ID 12345, got %d", invitations[0].ID)
	}
	if invitations[0].Repository.Name != "test-repo" {
		t.Errorf("expected repo name test-repo, got %s", invitations[0].Repository.Name)
	}
}

func TestAcceptRepositoryInvitation_Success(t *testing.T) {
	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPatch {
				t.Errorf("expected PATCH request, got %s", req.Method)
			}
			if req.URL.Path != "/user/repository_invitations/12345" {
				t.Errorf("expected path /user/repository_invitations/12345, got %s", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(bytes.NewBufferString("")),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	err := client.AcceptRepositoryInvitation(context.Background(), 12345)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateRuleset_Success(t *testing.T) {
	ruleset := &RulesetRequest{
		Name:        "Seraphine Default Branch Protection",
		Target:      "branch",
		Enforcement: "active",
		Conditions: Conditions{
			RefName: RefName{
				Include: []string{"~DEFAULT_BRANCH"},
				Exclude: []string{},
			},
		},
		Rules: []Rule{
			{
				Type: "pull_request",
				Parameters: &RuleParameters{
					RequiredApprovingReviewCount: 1,
				},
			},
		},
	}

	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPost {
				t.Errorf("expected POST request, got %s", req.Method)
			}
			if req.URL.Path != "/repos/owner/repo/rulesets" {
				t.Errorf("expected path /repos/owner/repo/rulesets, got %s", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusCreated,
				Body:       io.NopCloser(bytes.NewBufferString("{}")),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	err := client.CreateRuleset(context.Background(), "owner", "repo", ruleset)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateIssue_Success(t *testing.T) {
	mockResponseJSON := `{"number": 42}`

	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodPost {
				t.Errorf("expected POST request, got %s", req.Method)
			}
			if req.URL.Path != "/repos/brotherlogic/devcontainer-manager/issues" {
				t.Errorf("expected path /repos/brotherlogic/devcontainer-manager/issues, got %s", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusCreated,
				Body:       io.NopCloser(bytes.NewBufferString(mockResponseJSON)),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	resp, err := client.CreateIssue(context.Background(), "brotherlogic", "devcontainer-manager", "Build out an API", "Add a grpc api", []string{"seraphine-needs-requirements"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Number != 42 {
		t.Errorf("expected issue number 42, got %d", resp.Number)
	}
}

func TestListRepositoryInvitations_MetadataAndOmittedFields(t *testing.T) {
	mockJSON := `[
		{
			"id": 1001,
			"repository": {
				"id": 2001,
				"name": "repo-with-meta",
				"full_name": "otherorg/repo-with-meta",
				"owner": {
					"login": "otherorg"
				}
			},
			"inviter": {
				"login": "octocat"
			},
			"created_at": "2026-10-08T13:23:46Z"
		},
		{
			"id": 1002,
			"repository": {
				"id": 2002,
				"name": "repo-omitted-meta",
				"full_name": "otherorg/repo-omitted-meta",
				"owner": {
					"login": "otherorg"
				}
			}
		},
		{
			"id": 1003,
			"repository": {
				"id": 2003,
				"name": "repo-null-inviter",
				"full_name": "otherorg/repo-null-inviter",
				"owner": {
					"login": "otherorg"
				}
			},
			"inviter": null
		}
	]`

	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(mockJSON)),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	invitations, err := client.ListRepositoryInvitations(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(invitations) != 3 {
		t.Fatalf("expected 3 invitations, got %d", len(invitations))
	}

	if invitations[0].Inviter == nil || invitations[0].Inviter.Login != "octocat" {
		t.Errorf("expected inviter login octocat, got %+v", invitations[0].Inviter)
	}
	if invitations[0].CreatedAt != "2026-10-08T13:23:46Z" {
		t.Errorf("expected created_at 2026-10-08T13:23:46Z, got %q", invitations[0].CreatedAt)
	}

	if invitations[1].Inviter != nil {
		t.Errorf("expected nil inviter when omitted, got %+v", invitations[1].Inviter)
	}
	if invitations[1].CreatedAt != "" {
		t.Errorf("expected empty created_at when omitted, got %q", invitations[1].CreatedAt)
	}

	if invitations[2].Inviter != nil {
		t.Errorf("expected nil inviter when null, got %+v", invitations[2].Inviter)
	}
	if invitations[2].CreatedAt != "" {
		t.Errorf("expected empty created_at when omitted, got %q", invitations[2].CreatedAt)
	}
}

func TestCreateIssue_AssigneesAndOmitEmpty(t *testing.T) {
	tests := []struct {
		name           string
		labels         []string
		assignees      []string
		wantLabels     []string
		wantAssignees  []string
		expectLabels   bool
		expectAssignee bool
	}{
		{
			name:           "with assignees and nil labels",
			labels:         nil,
			assignees:      []string{"brotherlogic-automation"},
			wantAssignees:  []string{"brotherlogic-automation"},
			expectLabels:   false,
			expectAssignee: true,
		},
		{
			name:           "nil labels and nil assignees",
			labels:         nil,
			assignees:      nil,
			expectLabels:   false,
			expectAssignee: false,
		},
		{
			name:           "with labels and nil assignees",
			labels:         []string{"seraphine-auto"},
			assignees:      nil,
			wantLabels:     []string{"seraphine-auto"},
			expectLabels:   true,
			expectAssignee: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var captured map[string]any
			mockClient := &mockHTTPClient{
				doFunc: func(req *http.Request) (*http.Response, error) {
					bodyBytes, err := io.ReadAll(req.Body)
					if err != nil {
						t.Fatalf("failed to read request body: %v", err)
					}
					if err := json.Unmarshal(bodyBytes, &captured); err != nil {
						t.Fatalf("failed to unmarshal request body: %v", err)
					}
					return &http.Response{
						StatusCode: http.StatusCreated,
						Body:       io.NopCloser(bytes.NewBufferString(`{"number": 99}`)),
					}, nil
				},
			}

			client := NewClient("test-token", mockClient)
			resp, err := client.CreateIssue(context.Background(), "brotherlogic", "seraphine", "Alert", "Body", tc.labels, tc.assignees)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Number != 99 {
				t.Errorf("expected issue number 99, got %d", resp.Number)
			}

			rawLabels, hasLabels := captured["labels"]
			if hasLabels != tc.expectLabels {
				t.Errorf("labels key presence = %v, want %v (payload: %v)", hasLabels, tc.expectLabels, captured)
			}
			if tc.expectLabels {
				got, ok := rawLabels.([]any)
				if !ok || len(got) != len(tc.wantLabels) || got[0] != tc.wantLabels[0] {
					t.Errorf("labels = %v, want %v", rawLabels, tc.wantLabels)
				}
			}

			rawAssignees, hasAssignees := captured["assignees"]
			if hasAssignees != tc.expectAssignee {
				t.Errorf("assignees key presence = %v, want %v (payload: %v)", hasAssignees, tc.expectAssignee, captured)
			}
			if tc.expectAssignee {
				got, ok := rawAssignees.([]any)
				if !ok || len(got) != len(tc.wantAssignees) || got[0] != tc.wantAssignees[0] {
					t.Errorf("assignees = %v, want %v", rawAssignees, tc.wantAssignees)
				}
			}
		})
	}
}

func TestAPIError_EndpointsAndHelpers(t *testing.T) {
	t.Run("AcceptRepositoryInvitation 404 and 422", func(t *testing.T) {
		for _, tc := range []struct {
			code int
			body string
		}{
			{http.StatusNotFound, "Not Found"},
			{http.StatusUnprocessableEntity, "Validation Failed"},
		} {
			mockClient := &mockHTTPClient{
				doFunc: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: tc.code,
						Header:     http.Header{},
						Body:       io.NopCloser(bytes.NewBufferString(tc.body)),
					}, nil
				},
			}
			client := NewClient("test-token", mockClient)
			err := client.AcceptRepositoryInvitation(context.Background(), 555)
			if err == nil {
				t.Fatalf("expected error for status %d, got nil", tc.code)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.code {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, tc.code)
			}
			if apiErr.Operation == "" {
				t.Errorf("expected non-empty Operation")
			}
			if apiErr.Body != tc.body {
				t.Errorf("Body = %q, want %q", apiErr.Body, tc.body)
			}
			if !strings.Contains(apiErr.Error(), fmt.Sprintf("%d", tc.code)) || !strings.Contains(apiErr.Error(), tc.body) {
				t.Errorf("Error() = %q, expected it to contain status %d and body %q", apiErr.Error(), tc.code, tc.body)
			}
			if !IsStatusCode(err, tc.code) {
				t.Errorf("expected IsStatusCode(err, %d) to be true", tc.code)
			}
			if !IsStatusCode(err, http.StatusNotFound, http.StatusUnprocessableEntity) {
				t.Errorf("expected IsStatusCode(err, 404, 422) to be true")
			}
			if IsStatusCode(err, http.StatusInternalServerError) {
				t.Errorf("expected IsStatusCode(err, 500) to be false")
			}
			if IsRateLimitError(err) {
				t.Errorf("expected IsRateLimitError to be false for status %d", tc.code)
			}
		}
	})

	t.Run("ListRepositoryInvitations 500", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusInternalServerError,
					Header:     http.Header{},
					Body:       io.NopCloser(bytes.NewBufferString("server boom")),
				}, nil
			},
		}
		client := NewClient("test-token", mockClient)
		_, err := client.ListRepositoryInvitations(context.Background())
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *APIError, got %T: %v", err, err)
		}
		if !IsStatusCode(err, http.StatusInternalServerError) {
			t.Errorf("expected IsStatusCode(err, 500) to be true")
		}
		if IsRateLimitError(err) {
			t.Errorf("expected IsRateLimitError to be false")
		}
	})

	t.Run("CreateIssue 500", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusInternalServerError,
					Header:     http.Header{},
					Body:       io.NopCloser(bytes.NewBufferString("server boom")),
				}, nil
			},
		}
		client := NewClient("test-token", mockClient)
		_, err := client.CreateIssue(context.Background(), "owner", "repo", "t", "b", nil, nil)
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *APIError, got %T: %v", err, err)
		}
		if !IsStatusCode(err, http.StatusInternalServerError) {
			t.Errorf("expected IsStatusCode(err, 500) to be true")
		}
		if IsRateLimitError(err) {
			t.Errorf("expected IsRateLimitError to be false")
		}
	})

	t.Run("ListRepositoryInvitations 429 rate limit", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusTooManyRequests,
					Header:     http.Header{},
					Body:       io.NopCloser(bytes.NewBufferString("too many requests")),
				}, nil
			},
		}
		client := NewClient("test-token", mockClient)
		_, err := client.ListRepositoryInvitations(context.Background())
		if !IsStatusCode(err, http.StatusTooManyRequests) {
			t.Errorf("expected IsStatusCode(err, 429) to be true")
		}
		if !IsRateLimitError(err) {
			t.Errorf("expected IsRateLimitError to be true for 429")
		}
		wrapped := fmt.Errorf("wrapped: %w", err)
		if !IsStatusCode(wrapped, http.StatusTooManyRequests) || !IsRateLimitError(wrapped) {
			t.Errorf("expected helpers to match wrapped *APIError")
		}
	})

	t.Run("AcceptRepositoryInvitation 403 with X-RateLimit-Remaining 0", func(t *testing.T) {
		hdr := http.Header{}
		hdr.Set("X-RateLimit-Remaining", "0")
		mockClient := &mockHTTPClient{
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusForbidden,
					Header:     hdr,
					Body:       io.NopCloser(bytes.NewBufferString("forbidden")),
				}, nil
			},
		}
		client := NewClient("test-token", mockClient)
		err := client.AcceptRepositoryInvitation(context.Background(), 777)
		if !IsStatusCode(err, http.StatusForbidden) {
			t.Errorf("expected IsStatusCode(err, 403) to be true")
		}
		if !IsRateLimitError(err) {
			t.Errorf("expected IsRateLimitError to be true for 403 with X-RateLimit-Remaining: 0")
		}
	})

	t.Run("CreateIssue 403 with rate limit body", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusForbidden,
					Header:     http.Header{},
					Body:       io.NopCloser(bytes.NewBufferString(`{"message":"API Rate Limit Exceeded for user"}`)),
				}, nil
			},
		}
		client := NewClient("test-token", mockClient)
		_, err := client.CreateIssue(context.Background(), "owner", "repo", "t", "b", nil, nil)
		if !IsStatusCode(err, http.StatusForbidden) {
			t.Errorf("expected IsStatusCode(err, 403) to be true")
		}
		if !IsRateLimitError(err) {
			t.Errorf("expected IsRateLimitError to be true for 403 mentioning rate limit")
		}
	})

	t.Run("CreateIssue 403 non-rate-limit", func(t *testing.T) {
		hdr := http.Header{}
		hdr.Set("X-RateLimit-Remaining", "4999")
		mockClient := &mockHTTPClient{
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusForbidden,
					Header:     hdr,
					Body:       io.NopCloser(bytes.NewBufferString("Resource not accessible by integration")),
				}, nil
			},
		}
		client := NewClient("test-token", mockClient)
		_, err := client.CreateIssue(context.Background(), "owner", "repo", "t", "b", nil, nil)
		if !IsStatusCode(err, http.StatusForbidden) {
			t.Errorf("expected IsStatusCode(err, 403) to be true")
		}
		if IsRateLimitError(err) {
			t.Errorf("expected IsRateLimitError to be false for regular 403")
		}
	})

	t.Run("non-API and nil errors", func(t *testing.T) {
		plainErr := errors.New("boom")
		if IsStatusCode(plainErr, http.StatusInternalServerError) {
			t.Errorf("expected IsStatusCode to be false for non-API error")
		}
		if IsRateLimitError(plainErr) {
			t.Errorf("expected IsRateLimitError to be false for non-API error")
		}
		if IsStatusCode(nil, http.StatusOK) {
			t.Errorf("expected IsStatusCode to be false for nil error")
		}
		if IsRateLimitError(nil) {
			t.Errorf("expected IsRateLimitError to be false for nil error")
		}
	})
}

func TestIsCollaborator_True(t *testing.T) {
	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Errorf("expected GET request, got %s", req.Method)
			}
			if req.URL.Path != "/repos/owner/repo/collaborators/testuser" {
				t.Errorf("expected path /repos/owner/repo/collaborators/testuser, got %s", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(bytes.NewBufferString("")),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	isCollab, err := client.IsCollaborator(context.Background(), "owner", "repo", "testuser")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isCollab {
		t.Errorf("expected true, got false")
	}
}

func TestIsCollaborator_False(t *testing.T) {
	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Errorf("expected GET request, got %s", req.Method)
			}
			if req.URL.Path != "/repos/owner/repo/collaborators/noncollaborator" {
				t.Errorf("expected path /repos/owner/repo/collaborators/noncollaborator, got %s", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(bytes.NewBufferString("")),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	isCollab, err := client.IsCollaborator(context.Background(), "owner", "repo", "noncollaborator")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isCollab {
		t.Errorf("expected false, got true")
	}
}

func TestIsCollaborator_Error(t *testing.T) {
	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(bytes.NewBufferString("internal error")),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	_, err := client.IsCollaborator(context.Background(), "owner", "repo", "testuser")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestListOpenPullRequests_Success(t *testing.T) {
	mockJSON := `[
		{
			"id": 101,
			"number": 12,
			"title": "Add feature X",
			"state": "open",
			"user": {
				"login": "alice"
			},
			"head": {
				"sha": "abc1234",
				"ref": "feature-x"
			},
			"base": {
				"sha": "def5678",
				"ref": "main"
			},
			"html_url": "https://github.com/owner/repo/pull/12"
		}
	]`

	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Errorf("expected GET request, got %s", req.Method)
			}
			if req.URL.Path != "/repos/owner/repo/pulls" {
				t.Errorf("expected path /repos/owner/repo/pulls, got %s", req.URL.Path)
			}
			if req.URL.Query().Get("state") != "open" {
				t.Errorf("expected query param state=open, got %s", req.URL.Query().Get("state"))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(mockJSON)),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner", "repo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(prs) != 1 {
		t.Fatalf("expected 1 pull request, got %d", len(prs))
	}
	if prs[0].ID != 101 {
		t.Errorf("expected ID 101, got %d", prs[0].ID)
	}
	if prs[0].Number != 12 {
		t.Errorf("expected Number 12, got %d", prs[0].Number)
	}
	if prs[0].Title != "Add feature X" {
		t.Errorf("expected Title 'Add feature X', got %s", prs[0].Title)
	}
	if prs[0].State != "open" {
		t.Errorf("expected State 'open', got %s", prs[0].State)
	}
	if prs[0].User.Login != "alice" {
		t.Errorf("expected user alice, got %s", prs[0].User.Login)
	}
	if prs[0].Head.SHA != "abc1234" || prs[0].Head.Ref != "feature-x" {
		t.Errorf("expected head abc1234/feature-x, got %v", prs[0].Head)
	}
	if prs[0].Base.Ref != "main" {
		t.Errorf("expected base ref main, got %s", prs[0].Base.Ref)
	}
	if prs[0].HTMLURL != "https://github.com/owner/repo/pull/12" {
		t.Errorf("expected html_url https://github.com/owner/repo/pull/12, got %s", prs[0].HTMLURL)
	}
}

func TestListOpenPullRequests_Error(t *testing.T) {
	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(bytes.NewBufferString("error")),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	_, err := client.ListOpenPullRequests(context.Background(), "owner", "repo")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestGetPullRequestDetails_Success(t *testing.T) {
	mockJSON := `{
		"id": 102,
		"number": 42,
		"title": "Bug fix",
		"state": "open",
		"user": {
			"login": "bob"
		},
		"head": {
			"sha": "deadbeef",
			"ref": "fix-bug"
		},
		"base": {
			"sha": "feedface",
			"ref": "main"
		},
		"html_url": "https://github.com/owner/repo/pull/42",
		"commits": 3,
		"comments": 5,
		"review_comments": 2
	}`

	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Errorf("expected GET request, got %s", req.Method)
			}
			if req.URL.Path != "/repos/owner/repo/pulls/42" {
				t.Errorf("expected path /repos/owner/repo/pulls/42, got %s", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(mockJSON)),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	detail, err := client.GetPullRequestDetails(context.Background(), "owner", "repo", 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if detail.Number != 42 {
		t.Errorf("expected Number 42, got %d", detail.Number)
	}
	if detail.Commits != 3 {
		t.Errorf("expected Commits 3, got %d", detail.Commits)
	}
	if detail.Comments != 5 {
		t.Errorf("expected Comments 5, got %d", detail.Comments)
	}
	if detail.ReviewComments != 2 {
		t.Errorf("expected ReviewComments 2, got %d", detail.ReviewComments)
	}
	if detail.User.Login != "bob" {
		t.Errorf("expected user bob, got %s", detail.User.Login)
	}
}

func TestGetPullRequestDetails_Error(t *testing.T) {
	mockClient := &mockHTTPClient{
		doFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(bytes.NewBufferString("not found")),
			}, nil
		},
	}

	client := NewClient("test-token", mockClient)
	_, err := client.GetPullRequestDetails(context.Background(), "owner", "repo", 42)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestGetCommitCheckStatus(t *testing.T) {
	tests := []struct {
		name           string
		responseJSON   string
		statusCode     int
		expectedStatus CheckStatus
		expectErr      bool
	}{
		{
			name:           "empty check runs",
			responseJSON:   `{"total_count": 0, "check_runs": []}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusUnknown,
			expectErr:      false,
		},
		{
			name: "all successful",
			responseJSON: `{
				"total_count": 2,
				"check_runs": [
					{"id": 1, "status": "completed", "conclusion": "success"},
					{"id": 2, "status": "completed", "conclusion": "success"}
				]
			}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusSuccess,
			expectErr:      false,
		},
		{
			name: "in progress pending",
			responseJSON: `{
				"total_count": 2,
				"check_runs": [
					{"id": 1, "status": "completed", "conclusion": "success"},
					{"id": 2, "status": "in_progress", "conclusion": null}
				]
			}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusPending,
			expectErr:      false,
		},
		{
			name: "queued pending",
			responseJSON: `{
				"total_count": 1,
				"check_runs": [
					{"id": 1, "status": "queued", "conclusion": null}
				]
			}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusPending,
			expectErr:      false,
		},
		{
			name: "failure priority over pending",
			responseJSON: `{
				"total_count": 3,
				"check_runs": [
					{"id": 1, "status": "completed", "conclusion": "success"},
					{"id": 2, "status": "in_progress", "conclusion": null},
					{"id": 3, "status": "completed", "conclusion": "failure"}
				]
			}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusFailure,
			expectErr:      false,
		},
		{
			name: "timed out failure",
			responseJSON: `{
				"total_count": 1,
				"check_runs": [
					{"id": 1, "status": "completed", "conclusion": "timed_out"}
				]
			}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusFailure,
			expectErr:      false,
		},
		{
			name: "cancelled failure",
			responseJSON: `{
				"total_count": 1,
				"check_runs": [
					{"id": 1, "status": "completed", "conclusion": "cancelled"}
				]
			}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusFailure,
			expectErr:      false,
		},
		{
			name: "action required failure",
			responseJSON: `{
				"total_count": 1,
				"check_runs": [
					{"id": 1, "status": "completed", "conclusion": "action_required"}
				]
			}`,
			statusCode:     http.StatusOK,
			expectedStatus: CheckStatusFailure,
			expectErr:      false,
		},
		{
			name:           "http error",
			responseJSON:   `internal error`,
			statusCode:     http.StatusInternalServerError,
			expectedStatus: CheckStatusUnknown,
			expectErr:      true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockClient := &mockHTTPClient{
				doFunc: func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodGet {
						t.Errorf("expected GET request, got %s", req.Method)
					}
					if req.URL.Path != "/repos/owner/repo/commits/sha123/check-runs" {
						t.Errorf("expected path /repos/owner/repo/commits/sha123/check-runs, got %s", req.URL.Path)
					}
					return &http.Response{
						StatusCode: tc.statusCode,
						Body:       io.NopCloser(bytes.NewBufferString(tc.responseJSON)),
					}, nil
				},
			}

			client := NewClient("test-token", mockClient)
			status, err := client.GetCommitCheckStatus(context.Background(), "owner", "repo", "sha123")
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected error %v, got %v", tc.expectErr, err)
			}
			if status != tc.expectedStatus {
				t.Errorf("expected status %s, got %s", tc.expectedStatus, status)
			}
		})
	}
}
