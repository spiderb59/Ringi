# Personas — Ringi （稟議システム）

Ringi models a realistic multi-department Japanese company where **every user is classified by department and departmental tier** (`employee` 一般社員 → `manager` 課長／部門マネージャー → `department_head` 部長), with **multiple operational departments** — **Product Department （プロダクト部）**, **Sales Department （営業部）**, **Customer Service Department （カスタマーサービス部）**, plus **Finance & Corporate Administration （経理・管理部）** and **Internal Audit （内部監査室）** — and **multiple Department Heads** across (and within) departments.

These **ten personas** drive every user story in [stories.md](stories.md), including mandatory 2FA login (Email OTP via Mailpit locally + Passkeys / WebAuthn), managed RBAC, **department-chain IDOR isolation**, **Watchers / CC （参考共有）**, proper substantive rejection/return comments, a persistent **navbar notification bar** tracking every workflow update, a **print-friendly decided 稟議書 view**, an **actionable System Manager operational dashboard**, and **Audit CSV export**.

---

## P1. Sales Department Employee (Applicant) — 営業部 一般社員

- **Representative profile**: **Kenta Sato （佐藤 健太）**, 28 — **Sales Department （営業部）**, tier: `employee`.
- **RBAC role**: `applicant`
- **Working-day reality & frustrations**:
  - Submits client-travel expenses （経費）, vendor purchases （購買）, and paid leave （休暇）.
  - Under company authority rules （職務権限規程）, requests `>= ¥100,000` must include his Sales Department Head between his Sales Manager and Finance. On email/Excel he misroutes thresholds, loses track of whose desk his request is sitting on, and re-attaches `_v2_修正.xlsx` files when something is returned.
  - Hates receiving one-word email rejections like *"不可"* or *"NG"* with zero explanation of what policy was violated or whether he should submit a different proposal — expects **rejections （却下） and returns （差し戻し） to enforce a proper, substantive written comment**.
  - Wants a **notification bar in the top navbar with an unread count for each and every update** (when his Sales Manager approves Step 1 and moves it to the Department Head, when someone leaves a comment, when it is returned, rejected, or finally approved) so he never has to refresh threads wondering if anything moved.
  - **Department-chain privacy & selective CC （参考共有）**: Expects that neither a peer Sales employee nor anyone in Product or Customer Service can open his personal leave or expense request by guessing its URL/ID — *unless* Kenta explicitly adds a teammate as a **Watcher / CC （参考共有）** on a leave request so they can coordinate client handoffs during his absence.

---

## P2. Sales Department Manager (First-Line Approver) — 営業部 課長（部門マネージャー）

- **Representative profile**: **Misaki Takahashi （高橋 美咲）**, 39 — **Sales Department （営業部）**, tier: `manager` （課長）.
- **RBAC roles**: `approver`, `applicant`
- **Working-day reality & frustrations**:
  - Reviews daily expenses, leave, and purchases from Sales Department employees; also submits her own leave and travel expenses (via a manager chain / explicit upper-manager assignment to her Sales Department Head — resolving any step to the applicant themselves is strictly forbidden per Q2=B).
  - Needs a single oldest-first **Pending-Approvals Dashboard** after login, a persistent **navbar notification bar** showing every new assignment, resubmission, comment, delegation, and stale reminder with live unread count, and a clear separation between **差し戻し （Return for revision）** and **却下 （Reject — requiring a proper written rationale）**.
  - Needs upward supervisory visibility into submitted requests from employees in her Sales management chain, while having **zero** access to Product Department or Customer Service Department requests — and Sales employees below her must never see *her* own personal leave/expense requests.

---

## P3. Sales Department Head (Executive Approver) — 営業部 部長

- **Representative profile**: **Seiichi Yamamoto （山本 誠一）**, 48 — **Sales Department （営業部）**, tier: `department_head` （部長）.
- **RBAC roles**: `approver`, `applicant`
- **Working-day reality & frustrations**:
  - Inserted automatically into Sales approval chains when `amount_yen >= ¥100,000` (and serves as direct first-line approver when Sales Manager Takahashi submits her own request).
  - Signs in between executive meetings using a registered **Passkey (WebAuthn / Touch ID)** to satisfy mandatory 2FA without typing email codes.
  - Holds department-head visibility strictly over the **Sales Department** chain — despite being a 部長, he must **not** be able to view confidential requests inside the **Product Department** or **Customer Service Department** unless explicitly assigned to a cross-department chain.

---

## P4. Product Department Head (Co-Head / Peer Executive Approver) — プロダクト部 部長

- **Representative profile**: **Ren Tanaka （田中 蓮）**, 44 — **Product Department （プロダクト部）**, tier: `department_head` （部長 — Product has two Department Heads covering Engineering & Product Management, proving a company and even a single department can have **more than one Department Head**）.
- **RBAC roles**: `approver`, `applicant`
- **Working-day reality & frustrations**:
  - Reviews `>= ¥100,000` cloud/software and prototyping purchase requests from Product engineers and Product managers.
  - Demonstrates why `"is_department_head"` cannot be a global read-all flag: Tanaka-san can view submitted requests flowing up the **Product Department** chain, while IDOR checks block (`404 Not Found`) any attempt to inspect **Sales** or **Customer Service** requests by ID.

---

## P5. Customer Service Department Manager & Employee — カスタマーサービス部 マネージャー／社員

- **Representative profiles**:
  - **Mei Yoshida （吉田 芽衣）**, 37 — **Customer Service Department （カスタマーサービス部）**, tier: `manager` （課長）, RBAC roles: `approver`, `applicant`.
  - **Sora Kato （加藤 宙）**, 25 — **Customer Service Department （カスタマーサービス部）**, tier: `employee`, RBAC role: `applicant`.
- **Working-day reality & frustrations**:
  - Shift-based customer support operations where leave requests （休暇申請） and headset/equipment requests cannot stall unnoticed, every step transition needs an immediate navbar notification count update, and personal leave reasons must stay strictly confined to the Customer Service upward management chain (`Kato -> Yoshida -> CS Department Head`).

---

## P6. Proxy / Delegate Approver — 代理承認者（休暇時の代行承認者）

- **Representative profile**: **Daichi Mori （森 大地）**, 41 — **Sales Department （営業部）**, tier: `manager` （第二課 課長）.
- **RBAC roles**: `approver`, `applicant`
- **Working-day reality & frustrations**:
  - Designated as proxy （代理承認） while Sales Section 1 Manager Takahashi-san is on leave `[starts_at, ends_at)`.
  - Needs immediate notification in his **navbar notification bar** when a delegation is assigned to him and when steps arrive under that proxy rule, sees Takahashi-san's active steps badged *"高橋 美咲 の代理"*, loses proxy access to untouched requests once her leave window ends, and is blocked from ever proxy-approving his own requests.

---

## P7. Finance Final Approver — 経理承認者

- **Representative profile**: **Haruka Ito （伊藤 遥）**, 34 — **Finance & Administration Department （経理・管理部）**, tier: `manager`, functional role: `finance_approver`.
- **RBAC roles**: `approver`, `applicant`
- **Working-day reality & frustrations**:
  - Final cross-department approval step on Expense （経費） and Purchase （購買） chains across Product, Sales, and Customer Service, and occasionally added early as a **Watcher / CC （参考共有）** on large upcoming purchases so Finance can plan cashflow before the step reaches her desk.
  - Gains read/action visibility on another department's request **only because she is an instantiated step assignee or explicit Watcher （参考共有） on that submitted request** (never on unsubmitted drafts, and never on unshared department-internal Leave 休暇 chains).
  - Needs a clean **Print View （決裁済稟議書 印刷ビュー）** of decided (`approved` / `rejected`) requests so Finance can print or save a formal A4 稟議書 PDF with the approval seal grid （決裁欄） alongside vendor invoices for tax and physical binder filing.

---

## P8. Workflow & Operations Admin — 規程・ワークフロー管理者（総務担当）

- **Representative profile**: **Ayaka Nakamura （中村 彩香）**, 36 — **Finance & Administration Department （経理・管理部）**, tier: `manager`.
- **RBAC roles**: `workflow_admin`, `applicant`
- **Working-day reality & frustrations**:
  - Configures departments (Product, Sales, Customer Service, etc.), request types, and form-based approval chains (`user | role` targets + `min_amount_yen` thresholds) during April/October org changes （人事異動） via scoped RBAC permissions (`catalog:manage`, `departments:manage`) without needing full IT security superuser rights.

---

## P9. System & Security Manager — システム・情報セキュリティ管理者（情シス）

- **Representative profile**: **Takumi Kobayashi （小林 拓海）**, 33 — **Product / Corporate IT （情報システム・セキュリティ担当）**, tier: `manager`.
- **RBAC roles**: `admin`, `applicant`
- **Working-day reality & frustrations**:
  - Enforces **mandatory 2FA at login** — setting up his own **Passkey (WebAuthn)** from his admin account settings, running **Mailpit** locally for zero-dependency Email OTP 2FA, managing **RBAC** roles and granular permissions, classifying every user by department and tier, and enforcing **department-chain IDOR boundaries**.
  - **Hates passive "metric viewer" admin pages** that just render four vanity numbers (*"Users: 18, Requests: 42"*) and force him to hunt across five screens when something is stuck. Kobayashi-san needs a true **System Manager Operational Dashboard** — an actionable command center showing stalled workflows across departments (with ability to set up emergency delegation when a manager is out sick or trigger immediate stale-reminder runs), organisational & routing health alerts (e.g., a department missing an active Department Head or a chain pointing to a deactivated user, with 1-click fix actions), security exceptions (2FA failures, Passkey reset actions, session revocation), and live critical RBAC/admin audit activity — **plus direct access inside the Admin Panel (`/admin/docs`) to bilingual (`JP` / `EN`) living Architecture, Database Schema, and User/Admin Screen Design Docs** that always match the running binary.

---

## P10. Internal Auditor / J-SOX Compliance Reviewer — 内部監査担当

- **Representative profile**: **Kenji Fujimoto （藤本 賢治）**, 52 — **Internal Audit Office （内部監査室）**, tier: `department_head`.
- **RBAC role**: `auditor` (`audit:read`, `requests:read_all_submitted` — strictly read-only, zero create/approve/admin-write permissions)
- **Working-day reality & frustrations**:
  - Independently verifies across Product, Sales, and Customer Service that `>= ¥100,000` commitments passed through the respective department's Department Head, that rejected requests carry proper substantive written reasons, that 2FA logins, RBAC changes, Watchers/CC grants, and proxy approvals were logged, and that `audit_events` is database-enforced append-only — and exports filtered audit logs via **Audit CSV Export** straight into quarterly audit workpapers without mojibake.
