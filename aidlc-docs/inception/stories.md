# User Stories & Acceptance Criteria — Ringi （稟議システム）

> **Inception status**: Drafted for author review and editing in Unit 0 (**Gate 0**). No scaffolding or application code will be written until these stories are edited/approved by the author.

Personas referenced below are defined in [personas.md](personas.md):
- **P1** Sales Employee (`sales` / `employee`) — Kenta Sato
- **P2** Sales Manager (`sales` / `manager`) — Misaki Takahashi
- **P3** Sales Department Head (`sales` / `department_head`) — Seiichi Yamamoto
- **P4** Product Department Co-Head (`product` / `department_head`) — Ren Tanaka
- **P5** Customer Service Manager & Employee (`customer_service` / `manager` & `employee`) — Mei Yoshida & Sora Kato
- **P6** Proxy / Delegate Approver (`sales` / `manager`) — Daichi Mori
- **P7** Finance Final Approver (`finance_admin` / `finance_approver`) — Haruka Ito
- **P8** Workflow Operations Admin (`workflow_admin`) — Ayaka Nakamura
- **P9** System & Security Manager (`admin`) — Takumi Kobayashi
- **P10** Internal Auditor (`auditor`) — Kenji Fujimoto

---

## Epic 1 — Mandatory 2FA (Email OTP via Mailpit & Passkeys), Managed RBAC, Multi-Department Classification & Department-Chain IDOR

### US-01: Mandatory Two-Factor Sign-In via Email OTP (Mailpit Locally) or Passkey (WebAuthn)
**As a** user in any department signing in to Ringi,  
**I want** login to require a second factor — either a Passkey (WebAuthn) set up on my own account or a one-time Email OTP code (delivered via Mailpit in local development),  
**So that** a compromised password alone can never authorise approvals, submit requests, or open admin controls.

**Acceptance Criteria:**
1. Validating email + `argon2id` password transitions the login attempt only to a short-lived `2fa_pending` challenge state (`httpOnly` pre-auth cookie with zero access to `/api/v1/*` protected endpoints).
2. **Email OTP 2FA**:
   - Generates a `crypto/rand` 6-digit code, stores only its cryptographic hash with a 5-minute TTL and bounded attempt counter, and sends it via SMTP.
   - Local `compose.yaml` includes **Mailpit** pre-wired as the SMTP sink + web inbox so Email OTP 2FA works offline during development and testing.
3. **Passkey (WebAuthn / FIDO2) 2FA**:
   - When the account has one or more registered Passkeys, sign-in offers WebAuthn assertion (`navigator.credentials.get`) as the primary 2FA prompt, with Email OTP available as fallback.
4. Passing 2FA upgrades to a full `httpOnly`, `SameSite=Lax` authenticated session + CSRF token, consumes the challenge, and appends `auth.login_succeeded` (`method: passkey | email_otp`) to `audit_events`. Failed 2FA checks append `auth.2fa_failed`.

---

### US-02: Self-Service Passkey Setup (Including from Admin's Own Account) & Admin Recovery
**As a** System Manager (or Department Head / Manager / Employee),  
**I want** to enrol, label, and remove Passkeys directly from my own Account Security page — and, as a System Manager, reset lost Passkeys for locked-out staff,  
**So that** admins and approvers can use Touch ID / hardware security keys daily without permanent lockout risk.

**Acceptance Criteria:**
1. Every authenticated user (including the `admin` account from their own **Account Security** page) can complete WebAuthn registration ceremony, assign a device label, inspect last-used timestamps, and delete **only their own** passkeys (`credential.user_id == current_user.id`; cross-user IDs return `404 Not Found`).
2. Users holding RBAC `users:manage_2fa` can view Passkey enrolment status and execute an audited Passkey Reset (`security.passkeys_reset` in `audit_events`), returning that user cleanly to Password + Email OTP until they register a new Passkey.

---

### US-03: Multi-Department Organisation & Department-Wise User Classification
**As a** System or Department Admin organising a company with Product, Sales, Customer Service, and Finance departments (and multiple Department Heads),  
**I want** every user to be classified into a Department and a Departmental Tier (`employee` 一般社員, `manager` 課長／マネージャー, `department_head` 部長, plus optional same-department `reports_to_id`),  
**So that** approval chains and department-chain access rules mirror the real corporate hierarchy across multiple departments and multiple department heads.

**Acceptance Criteria:**
1. Ringi supports multiple departments (seeded with **Product Department プロダクト部**, **Sales Department 営業部**, **Customer Service Department カスタマーサービス部**, **Finance & Administration 経理・管理部**, and **Internal Audit 内部監査室**, plus admin-created departments).
2. **Multiple users can hold `department_head` (and `manager`)** — both across departments and **more than one Department Head within the same department** (e.g., Product Department Co-Heads).
3. Every user record requires `department_id` and `department_tier` (`employee`, `manager`, `department_head`), plus optional `reports_to_id` referencing an active higher-tier user in the same department.
4. Lists, queues, user directories, notifications, and audit views display each user's Department and Departmental Tier clearly.

---

### US-04: Managed Role-Based Access Control (RBAC)
**As a** System & Security Manager (`rbac:manage`),  
**I want** roles and fine-grained permissions to be managed as database data and assignable in combinations per user,  
**So that** duties are cleanly separated across Applicants, Approvers, Workflow Admins, System Managers, and read-only Internal Auditors.

**Acceptance Criteria:**
1. Seeded system roles map to granular permissions:
   - `applicant`: `requests:create`, `requests:read_own`
   - `approver`: `steps:act_assigned`, `delegations:manage_own`, `requests:read_department_subordinates`
   - `workflow_admin`: `catalog:manage`, `departments:manage`
   - `auditor`: `audit:read`, `requests:read_all_submitted` (strictly read-only across departments; zero approval or mutation permissions)
   - `admin`: `admin:dashboard`, `admin:docs`, `users:manage`, `users:manage_2fa`, `rbac:manage`, `catalog:manage`, `departments:manage`, `delegations:manage_any`, `jobs:trigger`, `audit:read`
2. Admins with `rbac:manage` can create/edit custom roles, toggle role permissions, and assign multiple roles per user — preventing removal of `rbac:manage` from the last active admin.
3. Every permission check is enforced server-side (`403 Forbidden`), and every RBAC change writes `admin.role_saved` / `admin.user_roles_updated` to `audit_events`.

---

### US-05: Strict Department-Chain & Workflow-Chain IDOR Enforcement
**As an** Employee, Manager, or Department Head in Product, Sales, or Customer Service,  
**I want** Ringi to restrict request access strictly to the applicant, the applicant's **upward chain inside the same department**, and explicitly instantiated workflow assignees/delegates,  
**So that** peer employees, subordinates, and managers or Department Heads from *other* departments can never inspect another user's request by tampering with request IDs (IDOR).

**Acceptance Criteria:**
1. **Unsubmitted Draft Isolation**: A `draft` request is visible and editable **only** by `request.applicant_id`. Every other user (including same-department managers, department heads, admins, and auditors) receives `404 Not Found`.
2. **Department-Chain Upward Visibility (Submitted Requests, `status <> 'draft'`)**:
   - **Self**: `caller.id == request.applicant_id` → **Allowed**.
   - **Same-Department Upward Manager / Department Head**: `caller.department_id == request.department_id` AND caller holds `requests:read_department_subordinates` AND caller sits strictly **above** the applicant in that department's chain (`manager` viewing an `employee` in their department chain; `department_head` viewing an `employee` or `manager` in their department) → **Allowed (read-only unless caller is also the currently `active` step assignee/delegate)**.
   - **Same-Department Peer or Downward Subordinate**:
     - Sales `employee` requesting another Sales `employee`'s request → **Denied (`404 Not Found`)**.
     - Sales `employee` requesting Sales `manager`'s request → **Denied (`404 Not Found`)**.
     - Sales `manager` requesting Sales `department_head`'s request → **Denied (`404 Not Found`)**.
   - **Cross-Department Isolation**:
     - Product `department_head` or Customer Service `manager` requesting a Sales request (where not an instantiated `step_instance` assignee/delegate) → **Denied (`404 Not Found`)**.
3. **Explicit Cross-Department Workflow Assignee, Temporary Delegation & Watchers / CC （参考共有）**:
   - Finance Approver views a Sales/Product Expense or Purchase request **only** because she is an instantiated `step_instance` assignee (or explicit Watcher) on that submitted request — and receives **`404 Not Found`** on an unshared Sales Leave （休暇） request that does not include Finance.
   - An explicit **Watcher / CC (`request_watchers`)** on a submitted request (`status <> 'draft'`) receives **read-only** visibility (cannot `approve`, `return`, `reject`, or edit request fields unless also holding that role on the step); if removed from `request_watchers`, read access ceases immediately (`404 Not Found`). Watchers still receive `404 Not Found` while a request is in `draft`.
   - An active Delegate (`starts_at <= now() < ends_at`, unrevoked) views requests where their principal owns the `active` step (or steps the delegate previously acted on); once the window expires, untouched requests return `404 Not Found`.
4. **Non-Enumeration**: Denied by-ID lookups across `/requests/{id}`, `/comments`, `/notifications/{id}`, `/delegations/{id}`, and `/passkeys/{id}` always return **`404 Not Found`**.

---

## Epic 2 — Daily Queues, Live Visibility & Persistent Navbar Notification Bar

### US-06: Pending-Approvals Dashboard ("Waiting for You", Oldest First)
**As a** Department Manager, Department Head, or Finance Approver returning to my desk,  
**I want** my home screen after 2FA login to show every request currently waiting on my action — sorted oldest-waiting first with live elapsed wait durations and the applicant's department,  
**So that** I clear the longest-stalled items first.

**Acceptance Criteria:**
1. Lands on the **Pending-Approvals Dashboard** (`/`), listing **only** `active` `step_instances` actionable by the caller (directly or via active delegation).
2. Ordered **oldest-waiting first** (`activated_at ASC`).
3. Displays request number (`IBM Plex Mono`), request type badge, title, `¥` amount, **applicant name + department badge** (`プロダクト部` / `営業部` / `カスタマーサービス部`), step label, elapsed wait time, `> 3 days` stale badge, and *"On behalf of \<Principal\>"* （\<本人\> の代理） badge.
4. Status is never shown by colour alone; empty queue renders a clear zero-pending state.

---

### US-07: Applicant's "My Requests", Department Subordinate View & Step Timeline
**As an** Applicant checking my own request (or a Department Manager / Department Head checking a subordinate's submitted request in my department chain),  
**I want** to inspect a live step-by-step timeline showing completed steps, active desk + wait time, upcoming steps, and comments,  
**So that** *"where is this request right now?"* is answered immediately.

**Acceptance Criteria:**
1. **My Requests** lists `applicant_id == current_user.id` across all statuses.
2. **Department Requests** (for `manager` / `department_head`) lists submitted requests strictly within their upward department chain (`US-05`).
3. Request Detail shows the full **Step Timeline** across review cycles, displaying every completed decision, substantive return/rejection reason, active step wait duration, and upcoming steps.

---

### US-08: Persistent Navbar Notification Bar with Live Count for Each and Every Update
**As an** Applicant, Approver, Delegate, or Manager working anywhere in Ringi,  
**I want** a persistent notification bar/tray in the top navbar displaying a live unread notification count and an entry for **each and every update** affecting my requests, approvals, comments, delegations, or reminders,  
**So that** every single step progression, comment, return, rejection, approval, delegation change, or stale alert is visible immediately with one click.

**Acceptance Criteria:**
1. The top navigation bar across every authenticated view renders the **Navbar Notification Control & Expandable Notification Bar / Drawer** with an exact unread counter (`IBM Plex Mono`, accessible `aria-label`, `0` / cleared state when all read).
2. Ringi generates a notification row (inside the same DB transaction as the triggering event) for **each and every workflow update**:
   - `step_assigned`: request submitted or advanced to your desk (or your active principal's desk under delegation).
   - `request_resubmitted`: returned request revised and resubmitted into your review chain.
   - `step_progressed`: intermediate step approved on the applicant's request (e.g., *"Step 1 approved by Sales Manager; now waiting on Sales Department Head"* — keeping the applicant notified at **every** step transition, not only at final completion).
   - `request_approved`: final step approved (`approved`).
   - `request_returned`: request returned （差し戻し） with the reviewer's return comment excerpt.
   - `request_rejected`: request rejected （却下） with the reviewer's proper rejection comment excerpt.
   - `comment_added`: new discussion comment posted on a request by another participant.
   - `watcher_added`: you were copied on a submitted request as a Watcher / CC （参考共有）.
   - `delegation_updated`: you were assigned as a proxy approver （代理承認） or an active delegation involving you was revoked.
   - `stale_reminder`: an active step on your desk (or delegated desk) crossed the stale threshold (`72h` default).
3. Each notification card shows an event icon + localized label (never colour alone), actor + department, request number/title, comment excerpt when present, timestamp, and unread indicator.
4. Clicking an item marks it read (`read_at = now()`) and navigates directly to the request or delegation screen; users can also mark individual items read or click **"Mark all as read"**. Cross-user notification IDs return `404 Not Found` (IDOR safe).

---

## Epic 3 — Submitting Requests & The Data-Driven Amount-Threshold Rule

### US-09: Creating Private Drafts and Submitting Department-Classified Requests
**As an** Applicant in Product, Sales, or Customer Service,  
**I want** to choose a request type (経費 Expense, 休暇 Leave, 購買 Purchase, 汎用 Generic), save a private draft, and submit it when complete,  
**So that** my request is tagged with my department and routed up my department's chain automatically.

**Acceptance Criteria:**
1. Requires `requests:create`. Renders common fields (`title`, `reason`, `amount_yen` per type policy) + type-specific fields.
2. Drafts stay strictly private to `applicant_id` and record `request.draft_created` in `audit_events`.
3. Submitting snapshots `department_id`, resolves `workflow_steps` against the applicant's department hierarchy and `amount_yen`, transitions to `in_review`, activates Step 1 (`activated_at = now()`), triggers `step_assigned` in the assignee's navbar notification bar, and audits `request.submitted` atomically.

---

### US-10: Automatic Amount-Threshold Step Insertion （金額条件による部門長ステップ自動挿入）
**As a** Workflow Admin enforcing corporate authority rules （職務権限規程） across Product, Sales, and Customer Service,  
**I want** chains to carry data-driven `min_amount_yen` thresholds (e.g., inserting `applicant_department_head` at `>= ¥100,000`),  
**So that** `>= ¥100,000` commitments always insert the applicant's own Department Head as data, never via hardcoded handler logic.

**Acceptance Criteria:**
1. `workflow_steps.min_amount_yen` is evaluated purely from database configuration data.
2. Against `[1: applicant_section_chief (always), 2: applicant_department_head (min ¥100,000), 3: finance_approver (always)]`:
   - `¥45,000` in Sales → **Sales Manager (Section Chief) → Finance Approver**.
   - `¥100,000` or `¥148,000` in Sales → **Sales Manager (Section Chief) → Sales Department Head → Finance Approver**.
   - `¥148,000` in Product → **Product Manager (Section Chief) → Product Department Head → Finance Approver** (resolving deterministically via `reports_to_id` / designated head when Product has multiple Department Heads).
3. Self-resolution is strictly forbidden (Gate 0 Q2=B): if any step in the selected request type's chain resolves to `applicant_id`, submission fails validation (`422`) rather than silently skipping steps — managers/department heads use an explicit upper-manager assignment or a manager-level request type.
4. Form previews the resolved chain live as `amount_yen` changes; resubmitting after a return re-evaluates thresholds against any edited amount.

---

## Epic 4 — Step Decisions: Approve, Return （差し戻し） vs. Proper-Comment Reject （却下）, and Comments

### US-11: Approving a Step and Emitting Step-Progress Notifications
**As an** Approver assigned (or delegated) to the active step,  
**I want** to approve the step with an optional comment,  
**So that** the request advances immediately to the next approver (or finishes as `approved`) while updating both the next approver's and the applicant's navbar notification bars.

**Acceptance Criteria:**
1. Requires `steps:act_assigned` + active step assignment/delegation + `actor.id != request.applicant_id`.
2. If another step follows: marks current step `approved`, activates next step (`activated_at = now()`), pushes `step_assigned` to the next approver's navbar notification bar **and** `step_progressed` to the applicant's navbar notification bar.
3. If final step: marks request `approved` (`completed_at = now()`) and pushes `request_approved` to the applicant's navbar notification bar.
4. Appends `step.approved` to `audit_events` atomically.

---

### US-12: Returning a Request for Revision （差し戻し — Return Is Not Rejection）
**As an** Approver requesting revisions on an incomplete request,  
**I want** to **Return （差し戻し）** it with a required substantive comment explaining what to fix,  
**So that** the applicant can edit and resubmit on the same request trail without treating it as a dead rejection.

**Acceptance Criteria:**
1. Requires a proper, substantive trimmed comment (minimum meaningful explanation, e.g., `>= 10` characters — rejecting empty strings, whitespace, or 1–2 character filler like `"NG"` / `"."` with `422 Unprocessable Entity` and localized guidance).
2. Marks the active step `returned`, cancels downstream `queued` steps in the cycle, sets `requests.status = 'returned'`, pushes `request_returned` (with comment excerpt) to the applicant's navbar notification bar, and audits `step.returned`.
3. Only `request.applicant_id` can edit fields in `returned` and click **Resubmit （再提出）**:
   - Increments `current_cycle` while preserving all prior cycle steps/comments in the timeline.
   - **Resumes directly at the step that returned it** (Gate 0 Q1=B) when the resolved chain structure is unchanged — pushing `request_resubmitted` / `step_assigned` to that returning step's assignee's navbar notification bar.
   - If the edited `amount_yen` changed the resolved chain structure (for example, crossing `>= ¥100,000` and inserting an earlier/new threshold step), re-instantiates the updated chain structure from the first changed/unapproved step (or Step 1) so no newly required threshold step can be bypassed.
   - Audits `request.resubmitted` atomically.

---

### US-13: Rejecting a Request with a Proper Mandatory Rationale Comment （却下）
**As an** Approver declining an unbudgeted or policy-violating proposal (and as an Applicant or Auditor reading the outcome),  
**I want** **Reject （却下）** to strictly enforce a proper, substantive explanation comment before terminating the request,  
**So that** no request can ever be killed silently or with meaningless one-character text (`"x"`, `"NG"`), and the exact rejection reasoning is permanently visible in the timeline, navbar notification bar, and audit trail.

**Acceptance Criteria:**
1. Client UI and server validation (`req.Validate()` + domain service invariant + DB constraint) require a **proper rejection comment**: trimmed non-whitespace text of at least `10` characters (`utf8.RuneCountInString(trimmed) >= 10`, with clear JA/EN validation messaging explaining that a concrete reason for rejection is required; e.g., 10 Japanese characters like `"予算枠超過のため今期は見送り"` or clear English prose). Blank, whitespace-only, or terse filler (`"no"`, `"NG"`, `"."`, `"---"`) fails with `422 Unprocessable Entity`.
2. Rejecting marks the active `step_instance` `rejected` with the full comment, cancels remaining `queued` steps, transitions `requests.status` permanently to `rejected` (`completed_at = now()`), pushes `request_rejected` (including the rejection comment) to the applicant's navbar notification bar, and writes `step.rejected` (with full comment metadata) to `audit_events`.
3. A `rejected` request is terminal and read-only, displaying the rejection banner, actor, timestamp, and full comment prominently at the top of the Request Detail view.

---

### US-13B: Applicant Withdrawal of a Submitted Request （取り下げ）
**As an** applicant,  
**I want** to withdraw my own submitted request while it is still in review,  
**So that** a request I no longer need does not consume approvers' time or end in a rejection that was never a judgement on its merits.

**Acceptance Criteria:**
1. Withdrawal is available **only** to the request's own `applicant_id` (`404 Not Found` on any other user), **only** while `requests.status = 'in_review'` (submitted and under review). Requests in a final decided state (`approved`, `rejected`, or already `withdrawn`) cannot be withdrawn (`409 Conflict`). Unsubmitted `draft` requests are out of scope for withdrawal — they are simply deleted (`DELETE /api/v1/requests/{requestId}`).
2. Withdrawing requires a short written reason following the same proper-comment discipline as reject/return (`>= 10` trimmed characters; `422 Unprocessable Entity` if blank or shorter) — the reason is permanently part of the record.
3. On withdrawal:
   - The currently `active` `step_instance` is marked `withdrawn` (`acted_at = now()`, `acted_by_id = applicant_id`, `comment = reason`).
   - All downstream `queued` steps in the current cycle are marked `cancelled`.
   - `requests.status` transitions to `withdrawn` (terminal, `completed_at = now()`).
   - The request immediately leaves every approver's Pending-Approvals Dashboard.
   - `request.withdrawn` (actor = applicant, reason attached) is appended atomically to `audit_events`.
4. The current active step's assignee (and active delegate, if any) and all **Watchers / CC** receive an in-app `request_withdrawn` notification in their **Navbar Notification Bar**.
5. A `withdrawn` request is terminal and read-only: it **cannot** be edited or resubmitted. Needing the approval again requires creating a new request (**withdrawal is NOT a return** — 差し戻し resumes, 取り下げ ends).

---

### US-14: Department-Chain & Workflow-Scoped Request Comments
**As an** authorised participant on a submitted request,  
**I want** to post timestamped comments on the request timeline that notify involved participants in their navbar notification bar,  
**So that** questions and answers never get lost in external chat.

**Acceptance Criteria:**
1. Enforces `US-05` department-chain & workflow participant scope (`404 Not Found` on cross-department unauthorized IDs; `403 Forbidden` for read-only `auditor`).
2. Posting a comment emits `comment_added` to the navbar notification bar of the applicant, active step assignee/delegate, and Watchers / CC (excluding the comment author themselves) and appends `comment.added` to `audit_events`.

---

### US-15: Watchers / CC （参考共有） for Non-Approver Visibility
**As an** Applicant copying a teammate on a Leave request for shift handoff (or a Manager copying Finance early on an upcoming Purchase),  
**I want** to add one or more active colleagues as **Watchers / CC （参考共有）** on a request without putting them in the approval chain,  
**So that** relevant stakeholders can follow the request's status and outcome in read-only mode without holding up or altering the approval chain.

**Acceptance Criteria:**
1. The applicant (on the request form or detail page) and authorised upward department managers / active chain approvers on that request can add or remove active users as **Watchers / CC （参考共有）** (`request_watchers`). Unauthorized outsiders receive `404 Not Found`.
2. While a request is in `draft`, watchers receive **no** notifications and **cannot** view the draft (`404 Not Found`). Once submitted (`status <> 'draft'`):
   - Watchers receive a `watcher_added` notification in their **Navbar Notification Bar** (plus outcome/comment updates `request_approved`, `request_rejected`, `request_returned`, `comment_added`).
   - Watchers see the request under a **"Shared with Me / CC （参考共有）"** tab alongside **My Requests**, and can open the Request Detail timeline (and Decided Print View once decided).
3. Watchers have **strictly zero approval authority** (`403 Forbidden` on `approve`/`return`/`reject` unless they are independently the active step's assignee/delegate) and cannot edit request fields.
4. Adding or removing a watcher appends `watcher.added` / `watcher.removed` to `audit_events`.

---

### US-16: Print-Friendly Decided 稟議書 View (`/requests/:id/print`)
**As an** Applicant, Finance Approver, or Manager filing a completed 稟議書 on paper or as an archival PDF,  
**I want** a dedicated, print-friendly **稟議書 （決裁書）** view for any decided (`approved` or `rejected`) request,  
**So that** the final record prints cleanly onto A4 paper with formal Japanese corporate formatting and zero web-app chrome.

**Acceptance Criteria:**
1. Available on decided requests (`status IN ('approved', 'rejected')`) exclusively to callers who pass the `US-05` IDOR check (applicant, upward same-department manager/head, chain step assignee/actor, Watcher/CC, or `auditor`); unauthorized callers receive `404 Not Found`, and undecided (`draft`/`in_review`/`returned`) requests do not render a final decision sheet (`409` / hidden action).
2. Renders a dedicated `/requests/:id/print` Vue route styled with `@media print` rules (hiding navbar, sidebars, and buttons; clean A4 pagination; crisp `ink #1C2321` on white/paper `#F6F2EA` borders using `Fraunces`, `Plus Jakarta Sans`, and `IBM Plex Mono`):
   - Formal **稟議書** header: Request Number, Request Type, Decision Banner/Stamp (`承認済 / APPROVED` or `却下 / REJECTED` — text + border shape, never colour alone), Department, Applicant, Submitted Date, and Final Decided Date.
   - **Approval Seal / Decision Grid （決裁欄）**: ordered box per step showing step title, approver name, explicit proxy notation (`"<本人> 代理: <代理者>"`) when acted via 代理承認, decision status, and date.
   - Full structured request body (`title`, `¥ amount`, `reason`, type-specific fields) and chronological decision/rejection comments (including prior return cycle context if applicable).
3. Includes a one-click **"Print / Save PDF （印刷・PDF保存）"** trigger (`window.print()`) and a return link back to Request Detail.

---

## Epic 5 — Leave Delegation （代理承認） & Stale-Step Reminders

### US-17: Approver Delegation During Leave （代理承認）
**As a** Manager or Department Head going on leave,  
**I want** to assign an eligible approver as my delegate for `[starts_at, ends_at)`,  
**So that** my pending approvals route to my proxy during my absence, notify the proxy in their navbar notification bar, and record `"acted on behalf of"` in the timeline and audit trail.

**Acceptance Criteria:**
1. Creating or revoking a delegation notifies `delegate_id` (`delegation_updated`) in their navbar notification bar and appends `delegation.created` / `delegation.revoked` to `audit_events`.
2. During `[starts_at, ends_at)` while unrevoked, `principal_id`'s active steps appear in `delegate_id`'s Pending Dashboard badged *"On behalf of \<Principal\>"*, block self-approval if `delegate_id == request.applicant_id`, and stamp `acted_by_id`, `on_behalf_of_id`, and `delegation_id` when acted upon.

---

### US-18: Scheduled Stale-Step Reminders （滞留リマインダー）
**As an** Approver,  
**I want** a background job to flag active steps waiting longer than the configured threshold (default `72h` / 3 days) and push an idempotent reminder into the navbar notification bar,  
**So that** stalled steps resurface before business deadlines slip.

**Acceptance Criteria:**
1. Runs inside the Go binary on a configurable interval with clean `SIGTERM` shutdown (`go-concurrency`), sets `reminded_at = now()`, pushes `stale_reminder` into the assignee's (and active delegate's) navbar notification bar, and appends `step.reminded` (`actor_kind = 'system'`) to `audit_events`.

---

## Epic 6 — Actionable System Manager Operational Dashboard, Administration, Audit & Demo Seed

### US-19: Actionable System Manager Operational Dashboard (Command Center, Not a Passive Metric Viewer)
**As a** System & Security Manager (`admin:dashboard`),  
**I want** `/admin` to be a real **operational command dashboard** — surfacing live workflow bottlenecks, organisational/routing misconfigurations, security & 2FA exceptions, and direct administrative actions rather than passive vanity counters,  
**So that** I can diagnose why requests are stuck across Product, Sales, or Customer Service and resolve the blocker directly from the dashboard.

**Acceptance Criteria:**
1. The System Manager Dashboard is **explicitly designed as an operational workspace, not a static chart/metric viewer**. Every summary indicator drills into or pairs directly with an actionable queue or control:
   - **Stalled & Blocked Workflows Triage Panel**: Lists active steps across all departments that are overdue (`> 3 days`) or blocked (e.g., assigned to an approver with no active delegate during absence or a recently deactivated user), showing Department, Request Type, Step, Assignee, Elapsed Wait Time, and **direct inline actions**: *"Assign Emergency Delegation （緊急代理承認設定）"* and *"Run Stale Reminder Sweep Now"*.
   - **Organisation & Chain Readiness Health Checks**: Automated live diagnostics flagging actionable configuration gaps with 1-click fix actions:
     - Any active department (`Product`, `Sales`, `Customer Service`, etc.) missing an active `manager` or active `department_head` (which would block role-based chains).
     - Any active `request_type` with zero steps, a deactivated named approver, or `finance_approver` role without an active holder.
     - Active users with zero RBAC roles assigned.
   - **Departmental Flow Matrix**: Live operational breakdown by department (`Product`, `Sales`, `Customer Service`, `Finance & Admin`) showing active in-review steps, overdue steps, returned items, and active delegations — clicking any department cell opens the filtered management/triage view.
   - **Security, 2FA & Session Operations Panel**: Recent `auth.2fa_failed` bursts, users requesting Passkey recovery (with direct **Reset Passkey** action), active user quick-search with **Revoke Sessions / Deactivate** and **Assign Department / RBAC Roles** shortcuts, plus Stale-Reminder worker status (last run timestamp, configured threshold, manual **"Trigger Check Now"** button).
   - **Live Governance Activity Stream**: Most recent high-priority security, RBAC, catalog, and emergency-delegation `audit_events` with 1-click jump into the pre-filtered Audit Explorer.
2. Guarded server-side by RBAC `admin:dashboard` (`403 Forbidden` for regular applicants/approvers); every operational action triggered from the dashboard (emergency delegation, manual reminder sweep, passkey reset, user session revocation) writes to `audit_events`.

---

### US-20: Workflow Admin Management of Multi-Department Structure, Request Types & Chains
**As a** Workflow Admin (`catalog:manage`, `departments:manage`),  
**I want** to manage departments (Product, Sales, Customer Service, etc.) and configure request types + ordered approval chains (`user | role` targets + `min_amount_yen` thresholds),  
**So that** org changes and authority thresholds are maintained cleanly as data.

**Acceptance Criteria:**
1. Supports multiple departments, multiple managers and multiple department heads per department, and structured chain forms (`applicant_section_chief`, `applicant_department_head`, `finance_approver`, or specific user + optional `min_amount_yen` — Gate 0 Q3=A). Audited in `audit_events`.

---

### US-21: System Admin User Classification, RBAC & 2FA Management
**As a** System Manager (`users:manage`, `rbac:manage`, `users:manage_2fa`),  
**I want** to manage users (classified by `department_id`, `department_tier`, and optional same-department `reports_to_id`), RBAC roles/permissions, account activation, and Passkey resets,  
**So that** department-chain routing, 2FA security, and IDOR isolation stay accurate.

**Acceptance Criteria:**
1. Validates same-department upward `reports_to_id`; revokes active sessions immediately on deactivation; prevents removing `rbac:manage` from the last active admin; logs all mutations to `audit_events`.

---

### US-22: Append-Only Audit Trail, Read-Only Auditor Explorer & Audit CSV Export (`audit:read`)
**As an** Internal Auditor (`auditor`) or System Manager,  
**I want** an immutable, append-only audit explorer filterable by department, request, actor (including `on_behalf_of`), event category, and date period — **with one-click CSV export of the filtered results**,  
**So that** every 2FA check, workflow transition, proper rejection reason, watcher share, proxy decision, and admin/RBAC action is provable after the fact and portable directly into audit workpapers.

**Acceptance Criteria:**
1. PostgreSQL `BEFORE UPDATE OR DELETE` trigger on `audit_events` blocks any mutation; zero `UPDATE`/`DELETE` queries exist on `audit_events` in `sqlc`.
2. `auditor` role has read-only access across submitted requests and audit logs with zero write capabilities anywhere in the system.
3. **Audit CSV Export (`GET /api/v1/admin/audit-events/export.csv`)**:
   - Guarded by RBAC `audit:read` (`403 Forbidden` otherwise) and accepts the exact same query filters as the Audit Explorer (`department_id`, `request`, `actor_id`, `event_type`, `from`, `to`).
   - Streams RFC 4180 CSV (`Content-Type: text/csv; charset=utf-8` with UTF-8 BOM so Japanese Excel opens kanji cleanly without mojibake).
   - Sanitises cell values against **CSV formula injection** (`go-security`: neutralizing leading `=`, `+`, `-`, `@`, `\t`, `\r` in free-text metadata/titles).
   - Appends an `audit.exported_csv` event (recording actor, applied filters, and exported row count) to `audit_events`.

---

### US-23: Explicit Multi-Department Demo Seed (`seed-demo`)
**As an** evaluator running Ringi locally,  
**I want** an explicit `seed-demo` command (never invoked in production startup) that populates **Product** (with 2 Department Heads), **Sales**, **Customer Service**, **Finance & Admin**, and **Internal Audit** with all 10 personas, RBAC roles, Mailpit-ready 2FA accounts, Watchers/CC examples, Print-View-ready decided requests, populated navbar notifications, stalled/misconfiguration examples for the System Manager Dashboard, and requests across every state,  
**So that** every persona flow is demoable in minutes.

**Acceptance Criteria:**
1. Explicit CLI command only; refuses to run when `APP_ENV=production`.
2. Seeds realistic multi-department data showcasing `>= ¥100,000` threshold routing, `returned` vs. proper-comment `rejected`, Watchers/CC （参考共有） across leave and purchase requests, Print-View-ready decided requests (`approved` & `rejected`), active `delegation`, `> 3 days` stalled items visible on both the Approver Dashboard and System Manager Operational Dashboard, populated navbar notification counts, and consistent `audit_events` ready for Audit CSV Export.

---

### US-24: Contract-First Per-Unit REST API & Docker-Hosted Swagger UI
**As a** backend/frontend engineer or reviewer inspecting and testing Ringi unit by unit,  
**I want** every capability to expose its own dedicated REST endpoint (`GET`, `POST`, `PUT`, `DELETE`) documented in `api/openapi.yaml` and hosted interactively via Swagger UI inside Docker Compose,  
**So that** each unit's API surface can be reviewed, tried interactively in the browser, and type-checked end-to-end against the Vue SPA.

**Acceptance Criteria:**
1. `compose.yaml` runs a `swagger-ui` service (`:8081`) serving `api/openapi.yaml` live against the local `app` (`:8080`) with cookie + `X-CSRF-Token` support (`withCredentials: true`).
2. Every resource and workflow capability has its own explicit endpoint using proper HTTP methods (`GET`, `POST`, `PUT`, `DELETE`) per [api-design.md](api-design.md) — with `audit_events` intentionally restricted to `GET` only.
3. Each unit (`U1`–`U7`) updates `api/openapi.yaml` in the same PR as its handlers, regenerates `web/src/api/schema.d.ts` via `openapi-typescript`, and passes a CI OpenAPI/TypeScript drift check.

---

### US-25: Bilingual Living Design & Diagram Docs (`docs/en`, `docs/jp`) Accessible in the Admin Panel
**As a** System Admin inspecting Ringi's architecture, database schema, and screen designs directly inside the Admin Panel,  
**I want** living bilingual (`docs/jp/` and `docs/en/`) Architectural Diagrams (local + production topology & flows), Database Schema Diagrams (updated on every migration), and Screen Design Documents (both User side and Admin side) embedded in the binary and rendered inside `/admin/docs`,  
**So that** the documentation and diagrams inside the running system never drift from the actual migrations, APIs, and screens.

**Acceptance Criteria:**
1. Every unit (`U1`–`U10`) maintains symmetric documents under `docs/en/` and `docs/jp/` covering:
   - `architecture/` — overall local stack + production topology diagrams, component layout, and end-to-end flows.
   - `database/` — complete `erDiagram`, table/column/index/FK specs, and append-only trigger definitions, **updated on every `goose` migration**.
   - `screens/user/` & `screens/admin/` — screen design documents for **both User-facing and Admin-facing screens** (layout, states, actions, RBAC/IDOR rules).
2. `docs/en/` and `docs/jp/` are embedded into the Go binary via `//go:embed` and served read-only via `GET /api/v1/admin/docs` and `GET /api/v1/admin/docs/{lang}/{category}/{slug}` (`admin:docs` RBAC guard, `fs.ValidPath` traversal-safe, `404` on unknown slugs).
3. Inside the Admin Panel (`/admin/docs`), System Admins can browse categories, render Markdown + Mermaid diagrams cleanly in Ringi's design tokens, and toggle seamlessly between Japanese (`jp`) and English (`en`).
4. CI verifies symmetric file parity between `docs/en/` and `docs/jp/`.
