package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractProjectName(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://github.com/brotherlogic/seraphine.git", "brotherlogic/seraphine"},
		{"https://github.com/brotherlogic/seraphine", "brotherlogic/seraphine"},
		{"git@github.com:brotherlogic/seraphine.git", "brotherlogic/seraphine"},
		{"git@github.com:brotherlogic/seraphine", "brotherlogic/seraphine"},
	}

	for _, tt := range tests {
		actual, err := extractProjectName(tt.url)
		if err != nil {
			t.Errorf("extractProjectName(%s) returned error: %v", tt.url, err)
			continue
		}
		if actual != tt.expected {
			t.Errorf("extractProjectName(%s) = %s; want %s", tt.url, actual, tt.expected)
		}
	}
}

func TestWorkflowsRemoveLabelLast(t *testing.T) {
	workflows := []struct {
		file           string
		label          string
		subIssueMarker string
	}{
		{
			file:           "seraphine-decompose.md",
			label:          "seraphine-decompose",
			subIssueMarker: "gh issue create --parent",
		},
		{
			file:           "seraphine-needs-deep-research.md",
			label:          "seraphine-needs-deep-research",
			subIssueMarker: "native GitHub child sub-issue",
		},
		{
			file:           "seraphine-needs-requirements.md",
			label:          "seraphine-needs-requirements",
			subIssueMarker: "native GitHub sub-issue",
		},
		{
			file:           "seraphine-needs-implementation-plan.md",
			label:          "seraphine-needs-implementation-plan",
			subIssueMarker: "native GitHub sub-issue",
		},
		{
			file:           "seraphine-break-down-issue.md",
			label:          "seraphine-break-down-issue",
			subIssueMarker: "native GitHub sub-issue",
		},
		{
			file:           "seraphine-bug.md",
			label:          "seraphine-bug",
			subIssueMarker: "native GitHub sub-issue",
		},
	}

	for _, wf := range workflows {
		t.Run(wf.file, func(t *testing.T) {
			path := filepath.Join("..", "..", ".agent", "workflows", wf.file)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed to read %s: %v", path, err)
			}
			content := string(data)

			removeMarker := "Remove the `" + wf.label + "`"
			removeIdx := strings.LastIndex(content, removeMarker)
			if removeIdx == -1 {
				t.Fatalf("%s does not contain label removal instruction %q", wf.file, removeMarker)
			}

			subIssueIdx := strings.Index(content, wf.subIssueMarker)
			if subIssueIdx == -1 {
				t.Fatalf("%s does not contain sub-issue creation instruction %q", wf.file, wf.subIssueMarker)
			}

			if removeIdx < subIssueIdx {
				t.Errorf("%s removes label %q (at index %d) before creating sub-issue %q (at index %d); label removal must be the last step",
					wf.file, wf.label, removeIdx, wf.subIssueMarker, subIssueIdx)
			}

			// Also verify Mermaid diagram ordering if both "Remove Label" and "Create Sub-" appear
			mermaidStart := strings.Index(content, "```mermaid")
			if mermaidStart != -1 {
				mermaidEnd := strings.Index(content[mermaidStart+10:], "```")
				if mermaidEnd != -1 {
					mermaid := strings.ToLower(content[mermaidStart : mermaidStart+10+mermaidEnd])
					mRemove := strings.Index(mermaid, "remove label")
					mSubIssue := strings.Index(mermaid, "create sub-issue")
					if mSubIssue == -1 {
						mSubIssue = strings.Index(mermaid, "create breakdown sub-issue")
					}
					if mRemove != -1 && mSubIssue != -1 && mRemove < mSubIssue {
						t.Errorf("%s Mermaid diagram places 'Remove Label' before 'Create Sub-Issue'", wf.file)
					}
				}
			}
		})
	}
}

func TestSeraphineSolveWorkflow(t *testing.T) {
	workflowPath := filepath.Join("..", "..", ".agent", "workflows", "seraphine-solve.md")
	data, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", workflowPath, err)
	}
	if !strings.Contains(string(data), "/solve") {
		t.Errorf("%s does not contain expected prompt /solve", workflowPath)
	}

	symlinkPath := filepath.Join("..", "..", ".agent", "workflows", "seraphine-solve")
	target, err := os.Readlink(symlinkPath)
	if err != nil {
		t.Fatalf("failed to read symlink %s: %v", symlinkPath, err)
	}
	if target != "seraphine-solve.md" {
		t.Errorf("symlink %s target = %q; want %q", symlinkPath, target, "seraphine-solve.md")
	}

	issuesPath := filepath.Join("..", "..", "ISSUES.md")
	issuesData, err := os.ReadFile(issuesPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", issuesPath, err)
	}
	issuesContent := string(issuesData)
	if !strings.Contains(issuesContent, "`seraphine-solve`") {
		t.Errorf("%s does not register `seraphine-solve`", issuesPath)
	}
	if !strings.Contains(issuesContent, "seraphine-solve.md") {
		t.Errorf("%s does not reference seraphine-solve.md", issuesPath)
	}
}

func TestSeraphineAdventOfCodeAgenticSolveWorkflow(t *testing.T) {
	workflowPath := filepath.Join("..", "..", ".agent", "workflows", "seraphine-adventofcode-agentic-solve.md")
	data, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", workflowPath, err)
	}
	content := string(data)

	requiredMarkers := []string{
		"brotherlogic/adventofcode-agentic",
		"brotherlogic-automation",
		"stuck",
		`^Solve (\d{4}) Day (\d{1,2}) Part ([12])$`,
		"wrong_answer",
		"duplicate_answer",
		"runtime_error",
		"timeout",
		"TOO_HIGH",
		"TOO_LOW",
		"aocctl spec",
		"go run ./cmd/aocctl spec",
		"AUTH_EXPIRED",
		"Refs #<ISSUE_NUMBER>",
		"solver/y<YYYY>-d<DD>-p<P>",
		`^solver/puzzles/.+\.go$`,
		"testdata/",
		"go vet ./...",
		"go test -race ./...",
		"--- Day",
		"--- Part Two ---",
		"Your puzzle answer was",
		"To play, please identify yourself",
		"validate-pr",
		"test",
		"automerge",
		"Closes #<ISSUE_NUMBER>",
		"Resolves #<ISSUE_NUMBER>",
		"15 minutes",
	}
	for _, marker := range requiredMarkers {
		if !strings.Contains(content, marker) {
			t.Errorf("%s does not contain required marker %q", workflowPath, marker)
		}
	}

	removeMarker := "Remove the `seraphine-adventofcode-agentic-solve`"
	removeIdx := strings.LastIndex(content, removeMarker)
	if removeIdx == -1 {
		t.Fatalf("%s does not contain label removal instruction %q", workflowPath, removeMarker)
	}
	diagnosticMarker := "diagnostic comment"
	diagIdx := strings.Index(content, diagnosticMarker)
	if diagIdx == -1 {
		t.Fatalf("%s does not contain blocker diagnostic instruction %q", workflowPath, diagnosticMarker)
	}
	if removeIdx < diagIdx {
		t.Errorf("%s places label removal (at %d) before blocker diagnostic instruction (at %d)", workflowPath, removeIdx, diagIdx)
	}

	symlinkPath := filepath.Join("..", "..", ".agent", "workflows", "seraphine-adventofcode-agentic-solve")
	target, err := os.Readlink(symlinkPath)
	if err != nil {
		t.Fatalf("failed to read symlink %s: %v", symlinkPath, err)
	}
	if target != "seraphine-adventofcode-agentic-solve.md" {
		t.Errorf("symlink %s target = %q; want %q", symlinkPath, target, "seraphine-adventofcode-agentic-solve.md")
	}

	issuesPath := filepath.Join("..", "..", "ISSUES.md")
	issuesData, err := os.ReadFile(issuesPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", issuesPath, err)
	}
	issuesContent := string(issuesData)
	if !strings.Contains(issuesContent, "`seraphine-adventofcode-agentic-solve`") {
		t.Errorf("%s does not register `seraphine-adventofcode-agentic-solve`", issuesPath)
	}
	if !strings.Contains(issuesContent, "seraphine-adventofcode-agentic-solve.md") {
		t.Errorf("%s does not reference seraphine-adventofcode-agentic-solve.md", issuesPath)
	}
}

func TestSeraphineNeedsImplementationPlanWorkflow(t *testing.T) {
	workflowPath := filepath.Join("..", "..", ".agent", "workflows", "seraphine-needs-implementation-plan.md")
	data, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", workflowPath, err)
	}
	content := string(data)

	forbiddenMarkers := []string{
		"Interactive Grilling Session",
		"/grill-me",
		"asking exactly one highly targeted question at a time",
		"Before asking any grilling questions",
	}
	for _, marker := range forbiddenMarkers {
		if strings.Contains(content, marker) {
			t.Errorf("%s must not contain interactive grilling marker %q", workflowPath, marker)
		}
	}

	requiredMarkers := []string{
		"Read Context & Parent PRD",
		"Perform Pre-Flight Codebase Analysis",
		"Autonomous Technical Design Evaluation",
		"Do **not** initiate an interactive grilling session",
		"Data Persistence & Schema",
		"API Boundaries & gRPC Contracts",
		"Backend Logic & Concurrency",
		"Frontend Architecture",
		"Security & Auth",
		"Error Handling & Fault Tolerance",
		"Technical Implementation Plan Formulation",
		"Key Design Decisions & Rationale",
		"Option A",
		"Proposed Architecture / System Design",
		"Schema & Protocol Buffer Changes",
		"Backend (Go) Implementation Details",
		"Frontend (React) Implementation Details",
		"Testing Strategy",
		"Post Plan, Create Breakdown Sub-Issue & Remove Label",
		"[Breakdown]",
		"seraphine-break-down-issue",
		"brotherlogic-automation",
		"Remove the `seraphine-needs-implementation-plan` label",
	}
	for _, marker := range requiredMarkers {
		if !strings.Contains(content, marker) {
			t.Errorf("%s does not contain required marker %q", workflowPath, marker)
		}
	}

	symlinkPath := filepath.Join("..", "..", ".agent", "workflows", "seraphine-needs-implementation-plan")
	target, err := os.Readlink(symlinkPath)
	if err != nil {
		t.Fatalf("failed to read symlink %s: %v", symlinkPath, err)
	}
	if target != "seraphine-needs-implementation-plan.md" {
		t.Errorf("symlink %s target = %q; want %q", symlinkPath, target, "seraphine-needs-implementation-plan.md")
	}
}
