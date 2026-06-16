# Slide 1 — Title

**Gopher Bank Digital Banking Platform**
*A Banking Modernization Initiative by IBM Consulting*

Presenters:

* Fernando Cano
* Layssa Gonzales
* Erick Santibañez

# Slide 2 — Business Challenge

### The Challenge

Gopher Bank relied on manual and fragmented processes.

As the bank grows, it needs:

* Digital customer self-service
* Faster account management
* Secure money transfers
* Better operational visibility
* Administrative controls for compliance

### Goal

Build a centralized banking platform that supports customers, bank staff, and administrators.

# Slide 3 — Our Solution

### Introducing Gopher

A digital banking platform designed around three user groups:

| User      | Purpose                             |
| --------- | ----------------------------------- |
| Client    | Manage personal finances            |
| Executive | Serve customers and manage accounts |
| Admin     | Govern the banking ecosystem        |

**Value proposition**

* Faster operations
* Better customer experience
* Stronger controls
* Complete transaction visibility

# Slide 4 — Client Experience

### What Clients Can Do

* View combined balance across accounts
* Review account details
* Monitor transaction history
* Transfer funds
* Manage credentials

### Why It Matters

Customers can perform common banking activities without visiting a branch.

```mermaid
flowchart LR

    C[Client]

    C --> C1[View Accounts]
    C --> C2[Review Transactions]
    C --> C3[Transfer Funds]

```

# Slide 5 — Executive Operations

### Tools for Bank Staff

Executives can:

* Create customers
* Open accounts
* Deposit funds
* Withdraw funds
* Review customer activity
* Block and unblock accounts
* Initiate transfers on behalf of customers

### Business Impact

Reduces operational friction while maintaining oversight.

```mermaid
flowchart LR

    E[Executive]

    E --> E1[Create Clients]
    E --> E2[Manage Accounts]
    E --> E3[Deposit & Withdraw]
    E --> E4[Assist Customers]

```

# Slide 6 — Administrative & Compliance Controls

### Administrative Capabilities

Admins can:

* Monitor bank-wide statistics
* Create executive users
* Audit transactions
* Manage compliance controls

### Freeze Tokens

A special mechanism allows authorized authorities to freeze accounts when required.

This introduces:

* Regulatory support
* Traceability
* Controlled intervention

```mermaid
flowchart LR

    A[Admin]

    A --> A1[System Statistics]
    A --> A2[Audit Transactions]
    A --> A3[Create Executives]
    A --> A4[Manage Freeze Tokens]
```

# Slide 7 — Security & Trust

### Security Principles

* Authentication for all users
* Password management
* Role-based access control
* Account status management
* Transaction tracking
* Rate limiting protections
* Audit trails

### Why It Matters

Protecting customer funds and ensuring trust in the platform.

# Slide 8 — Transfer Lifecycle

### Transfer Lifecycle

```mermaid
flowchart LR

    REQUEST[Transfer Request]
    VALIDATE[Validate Accounts & Funds]
    PROCESS[Process Transfer]
    RECORD[Create Transaction Records]

    SUCCESS[Completed]
    FAILED[Failed]

    REQUEST --> VALIDATE
    VALIDATE --> PROCESS
    PROCESS --> RECORD

    RECORD --> SUCCESS
    PROCESS --> FAILED
```

### Outcome

Reliable and traceable money movement.

# Slide 9 — High-Level Architecture

### High-Level Architecture

```mermaid
flowchart TD

    UI[Web Application]
    API[Banking API]
    SERVICES[Business Logic]
    DB[(Database)]

    UI --> API
    API --> SERVICES
    SERVICES --> DB
```

# Slide 10 — Results, Outcomes and Lessons Learned

### What We Delivered

✓ Banking API

✓ Client-facing web application

✓ Secure authentication

✓ Transaction management

✓ Role-based operations

✓ Administrative controls

✓ Audit capabilities

### Key Learnings

#### Understanding the Business Before Building the Technology

We learned the importance of translating banking requirements into practical digital workflows.

#### Security Must Be Designed From The Beginning

Financial systems require strong controls, auditability, and role-based access to protect customers and the institution.

#### Reliability Is Critical When Managing Money

Operations such as transfers and balance updates must be accurate, traceable, and consistent.

#### Collaboration Drives Better Outcomes

Building the platform required continuous coordination across the team to align business needs, technical design, and implementation.
