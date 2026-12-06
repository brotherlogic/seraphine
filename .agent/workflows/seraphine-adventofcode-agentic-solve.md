# 🧩 The `seraphine-adventofcode-agentic-solve` Label Workflow

When a GitHub issue is labeled with `seraphine-adventofcode-agentic-solve`, the AI assistant (**Seraphine**) runs this dedicated, hands-free Advent of Code solver workflow for `brotherlogic/adventofcode-agentic`, isolated from `seraphine-solve`.

## 🔄 Workflow Lifecycle

```mermaid
graph TD
    A[Issue Labeled seraphine-adventofcode-agentic-solve] --> B[1. Trust & Eligibility Gate]
    B -->|Untrusted Author| Z[Silently Ignore & Stop]
    B -->|Closed / stuck / Malformed| G[Diagnostic Comment if Open]
    B -->|Eligible| C[2. Full Comment History Review]
    C --> D[3. Private Spec Retrieval via aocctl spec]
    D -->|AUTH_EXPIRED / 3 Retries Failed| G
    D -->|Spec Retrieved| E[4. Stale / Duplicate PR Guard]
    E --> F[5. Strict TDD & Guardrail-Compliant Edits]
    F -->|Tests Fail After 3 Cycles| G
    F -->|Tests Pass| H[6. Branch, PR & Hands-Free CI Monitoring]
    H -->|CI / Automerge Stalled or Failed| G
    H -->|PR Merged| I[7. Remove Label as Final Step & Terminate]
    G --> I
```

---

## 📋 Phase Guidelines

### 1. Trust & Eligibility Gate
* **Eligible Issues:** Only process issues in `brotherlogic/adventofcode-agentic` that meet **all** of the following criteria:
  - State is `OPEN`.
  - Authored by `brotherlogic` or `brotherlogic-automation`.
  - Does **not** carry the `stuck` label.
  - Title strictly matches `^Solve (\d{4}) Day (\d{1,2}) Part ([12])$`.
* **Untrusted Authors:** Silently ignore issues authored by untrusted external users — make **no** code changes, post **no** comments, and perform **no** label edits.
* **Trusted Ineligible Issues:** For trusted-author issues (`brotherlogic` or `brotherlogic-automation`) that are closed, carry the `stuck` label, or have a malformed title:
  - If the issue is open, post a concise diagnostic comment explaining why it is ineligible.
  - Proceed directly to Step 7 to remove the `seraphine-adventofcode-agentic-solve` label as the final step.

### 2. Full Comment History Review
* Before fetching specs or editing code, read **all** prior comments on the issue to extract:
  - Attempt tables and failure classes (`wrong_answer`, `duplicate_answer`, `runtime_error`, `timeout`).
  - Previously rejected answers so they are never repeated.
  - Inferred numeric bounds (`TOO_HIGH` / `TOO_LOW`) to constrain the solution search space.

### 3. Private Spec Retrieval (`aocctl spec`)
* Retrieve the puzzle specification using the private CLI:
  ```bash
  aocctl spec --year <Y> --day <D> --part <P>
  ```
  - Fall back to `go run ./cmd/aocctl spec --year <Y> --day <D> --part <P>` if `aocctl` is missing from `$PATH`.
* **Retry & Failure Policy:**
  - Retry transient RPC or network errors up to **3 times** with short backoff.
  - Fail fast on `AUTH_EXPIRED` or unconfigured session errors and proceed to Step 7 blocker handling.
* **Privacy & Blindness Rules:**
  - Remain strictly blind to real puzzle inputs.
  - Never access Advent of Code directly (via HTTP, curl, or browser) and never commit or post AoC prose boilerplate, real inputs, or session cookies.

### 4. Stale / Duplicate PR Guard
* Before creating a new branch, inspect open pull requests in `brotherlogic/adventofcode-agentic` authored by `brotherlogic-automation` whose body references `Refs #<ISSUE_NUMBER>` or whose head branch matches `solver/y<YYYY>-d<DD>-p<P>*`.
* If a matching open PR exists, check out and resume/update that existing branch rather than opening a duplicate PR.

### 5. Strict TDD & Guardrail-Compliant Edits
* **Allowed File Scope:** Only add or modify Go files strictly matching `^solver/puzzles/.+\.go$` (specifically `solver/puzzles/y<YYYY>/day<DD>.go`, `solver/puzzles/y<YYYY>/day<DD>_test.go`, `solver/puzzles/all.go`, and `solver/puzzles/all_test.go`).
* **Forbidden Paths & Content:**
  - Never touch `testdata/`, non-Go files, or any paths outside `solver/puzzles/`.
  - Never embed copyrighted AoC prose boilerplate markers (`--- Day`, `--- Part Two ---`, `Your puzzle answer was`, `To play, please identify yourself`).
* **Local Verification:**
  - Develop sample-driven tests first (TDD) and verify locally with `go vet ./...` and `go test -race ./...`.
  - Cap local TDD/debug fix cycles at **3 iterations**.

### 6. Branch, PR & Hands-Free CI Monitoring
* **Branch & PR Creation:**
  - Push changes to branch `solver/y<YYYY>-d<DD>-p<P>`.
  - Open (or update) a Pull Request whose body uses **`Refs #<ISSUE_NUMBER>`** — explicitly **never** use `Closes #<ISSUE_NUMBER>` or `Resolves #<ISSUE_NUMBER>` so the Controller retains lifecycle ownership until real-input AoC verification succeeds.
* **Hands-Free CI Monitoring:**
  - Monitor GitHub Actions checks (`validate-pr`, `test`, and `automerge`) in-session for up to ~15 minutes.
  - If `main` advances mid-session, rebase onto `origin/main`, re-run `go test -race ./...`, and push.
  - If `validate-pr` or `test` fails, inspect the workflow logs and push fixes, capped at **3 CI fix iterations**.

### 7. Unresolvable Blocker Handling & Label Removal Ordering
* **Unresolvable Blockers:** If blocked before PR merge (including `AUTH_EXPIRED`, `aocctl` unreachable after 3 retries, sample tests or CI still failing after 3 iterations, or `automerge` stalled past ~15 minutes):
  - Post a concise, privacy-safe diagnostic comment on the issue (containing **zero** AoC prose, real inputs, or session cookies) summarizing the blocker details and any associated PR URL.
* **Very Final Step:** Remove the `seraphine-adventofcode-agentic-solve` label from the issue strictly as the **very final step** — only **after** the PR has merged to `main` (or after posting the blocker diagnostic comment) — and terminate immediately without processing any other labels.
