# Inception Review Questions — Gate 0

While reviewing and editing [stories.md](stories.md), please confirm or adjust the four workflow edge-case defaults below (either by editing `[Answer]:` on the branch or commenting on the PR):

---

### Q1. Resubmission After Return （差し戻し後の再提出ルート）
Suppose a ¥150,000 purchase request passes **Step 1 (Section Chief 課長)**, reaches **Step 2 (Department Head 部長)**, and the 部長 returns （差し戻し） it asking the applicant to revise the vendor quote and breakdown. When the applicant edits the request (potentially changing the amount or justification) and clicks **Resubmit （再提出）**:

- **A) Restart from Step 1 of the newly evaluated chain, preserving Cycle 1 history in the timeline (Recommended)** — matches standard Japanese 稟議 governance because the Section Chief must see any edits made to the amount or terms before it goes back up to the Department Head / Finance, while Cycle 1's approvals and return comment stay permanently visible above Cycle 2.
- **B) Resume directly at the step that returned it** (unless the edited amount changed the chain structure).

[Answer]: B

---

### Q2. Self-Approval When an Approver Submits Their Own Request
Section Chiefs （課長） and Department Heads （部長） also submit their own expense or leave requests (`applicant` + `approver` roles). When Sales Section Chief Takahashi submits an expense whose chain starts with `applicant_section_chief`:

- **A) Automatically skip/escalate any step that resolves to the applicant themselves, provided at least one distinct approver remains in the chain; fail validation if no distinct approver exists (Recommended)** — prevents self-approval while letting a 課長's request route cleanly to the 部長 → 経理 without needing duplicate `"Expense (for Managers)"` request types.
- **B) Strictly forbid resolving a step to the applicant and require a separate request type / explicit upper-manager assignment.**

[Answer]: B

---

### Q3. Organisational Role Targets in Approval Chains
Section 3 specifies that each chain step targets *"a specific user or a role (e.g. 'the applicant's section chief')"*. For v1, our draft model supports three built-in organisational role targets alongside any specific named user:
1. `applicant_section_chief` （申請者の所属課長 — resolved via `applicant.department.section_chief_id`）
2. `applicant_department_head` （申請者の所属部長 — resolved via `applicant.department.department_head_id`）
3. `finance_approver` （経理承認者 — resolved via designated Finance approver）

Is this set of organisational role targets right for v1, or would you also like admin-defined custom approval groups?

- **A) Those three organisational roles + specific named users are sufficient and crisp for v1 (Recommended)**
- **B) Allow admin-defined custom approval roles/groups as well**

[Answer]: A

---

### Q4. Local Docker Compose Host Ports (`U1`)
To avoid clashing with other local projects on `5432` or `8080`, what default host ports should `compose.yaml` bind (overridable via `.env`)?

- **A) App `:8080`, PostgreSQL `:5432` (overridable via `HTTP_PORT` / `POSTGRES_PORT` in `.env`) (Recommended)**
- **B) App `:8080`, PostgreSQL `:5434` by default to avoid existing local Postgres instances**

[Answer]: B
