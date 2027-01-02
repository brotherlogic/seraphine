# 🛠️ The `seraphine-needs-implementation-plan` Label Workflow

When a sub-issue is labeled with `seraphine-needs-implementation-plan`, the AI assistant (**Seraphine**) is triggered to autonomously formulate a concrete, technical design and step-by-step implementation blueprint before any code changes are made.

## 🔄 Workflow Lifecycle

```mermaid
graph TD
    A[Sub-Issue Labeled seraphine-needs-implementation-plan] --> B[1. Read Context & Parent PRD]
    B --> C[2. Perform Pre-Flight Codebase Analysis]
    C --> D[3. Autonomous Technical Design Evaluation]
    D --> E[4. Technical Implementation Plan Formulation]
    E --> F[5. Post Plan, Create Breakdown Sub-Issue & Remove Label]
```

---

## 📋 Phase Guidelines

### 1. Read Context & Parent PRD
Seraphine reads the sub-issue description, extracts the reference link to the parent issue, and retrieves the approved Product Requirements Document (PRD) posted as a comment on the parent issue. This grounds all architectural decisions in the defined scope and user requirements.

### 2. Perform Pre-Flight Codebase Analysis
Before making technical design decisions or drafting the implementation plan, Seraphine must perform a comprehensive scan of the codebase to gain a complete understanding of relevant schemas, services, packages, and UI files.
* **Scan Areas:**
  - Protocol Buffers: Files under `/proto/` that define the data model.
  - Backend: Directory structure and Go code under `/internal/` and `/cmd/`.
  - Frontend: React components and styles under `/frontend/src/` (if present).
* **Action:** Synthesize a concise "Pre-Flight Analysis" summary highlighting existing structures that will be affected by the plan, and include it in the finalized implementation plan comment.

### 3. Autonomous Technical Design Evaluation
Do **not** initiate an interactive grilling session or wait for user confirmation of recommended defaults. Instead, Seraphine autonomously evaluates each mandatory design area below—grounding every choice in the parent PRD and pre-flight codebase analysis—and selects sensible, idiomatic, best-practice defaults.
* **Precondition:** Before making design decisions, the agent must ensure a thorough understanding of the codebase, the issue, and the context from previous phases.
* **Autonomous Decision Rules:**
  - **Self-Contained Resolution:** Resolve technical design ambiguities directly by applying codebase conventions and best-practice defaults rather than prompting the user with questions.
  - **Document Rationale:** Record key design decisions, chosen defaults, and brief rationale (including trade-offs or alternatives considered where relevant) in the implementation plan so maintainers can review them asynchronously.
  - **Escalation Only on Hard Blockers:** Proceed directly to Phase 4 unless an unresolvable contradiction or missing requirement in the parent PRD prevents any viable technical design.
* **Mandatory Evaluation Areas:**
  1. **Data Persistence & Schema:** Determine whether new `.proto` messages/fields or changes to how data is serialized and stored via `pstore` are needed, and select the cleanest schema representation.
  2. **API Boundaries & gRPC Contracts:** Determine whether new gRPC service definitions, RPC methods, or custom request/response models are needed.
  3. **Backend Logic & Concurrency:** Identify affected Go packages and logic, and decide on appropriate concurrency patterns (contexts, channels, waitgroups).
  4. **Frontend Architecture:** Identify affected React components, custom hooks, or routes, and determine how responsiveness and the premium styling system should be applied.
  5. **Security & Auth:** Evaluate authentication, permission, or GitHub OAuth implications and select safe defaults.
  6. **Error Handling & Fault Tolerance:** Define how both frontend and backend handle offline states, network latency, API failures, or corrupt inputs.

### 4. Technical Implementation Plan Formulation
Once all mandatory evaluation areas have been resolved with recommended defaults, Seraphine compiles the blueprint.
* **Format:** The Implementation Plan must include the concise **Pre-Flight Analysis** summary, a **Key Design Decisions & Rationale** section documenting the autonomous Phase 3 defaults, and adhere to **Option A** structure:
  1. **Proposed Architecture / System Design:** A high-level overview of backend and frontend components.
  2. **Schema & Protocol Buffer Changes:** Specific `.proto` modifications (field numbers, types, message structures).
  3. **Backend (Go) Implementation Details:** File paths, package design, gRPC server methods, storage wrapper functions, and logic modifications.
  4. **Frontend (React) Implementation Details:** Component names, hook usage, routes, CSS design tokens, and styling updates.
  5. **Testing Strategy:** Plan for backend Go tests (`go test -v ./...`), integration verifications, and manual frontend testing steps.

### 5. Post Plan, Create Breakdown Sub-Issue & Remove Label
Seraphine posts the finalized implementation plan to the sub-issue using premium markdown formatting (collapsible `<details>` blocks, interactive task lists `- [ ]`, Mermaid diagrams, and direct file path links).
* **Action:**
  1. Programmatically create a new **native GitHub sub-issue**:
     - **Sub-Issue Title:** `[Breakdown] <Parent Issue Title>`
     - **Sub-Issue Label:** `seraphine-break-down-issue`
     - **Assignee:** `brotherlogic-automation`
     - **Sub-Issue Description:** A link referencing the `[Implementation Plan]` issue and instructing the agent to begin the issue breakdown. Ensure the native GitHub sub-issue relationship is established with the `[Implementation Plan]` issue (not the requirements issue).
  2. **Remove the Label (Final Step):** Remove the `seraphine-needs-implementation-plan` label from the current `[Implementation Plan]` issue as the **final step** after the breakdown sub-issue has been created.
