## Bank Account Opening Basic

```mermaid
sequenceDiagram
    actor Client
    actor CSR as Customer Service Representative
    actor Executive

    Client->>CSR: Request to open a bank account

    CSR->>CSR: Validate if client is already registered

    alt Client not registered
        CSR->>CSR: Register client in system
    else Client already registered
        CSR->>CSR: Continue process
    end

    CSR->>CSR: Create bank account (status: PENDING_APPROVAL)

    CSR->>Executive: Request account validation and approval

    Executive->>Executive: Review account details
    Executive->>CSR: Approve account

    CSR->>Client: Provide account details
```

## Bank Account Opening

Actors

- Client
- CSR (Customer Service Representative)
- Executive
- Web Application
- API
- Database

## Bank Account Transfer

- Client
- Web Application
- API
- Database

## Bank Account Deposit/Withdrawal

- Client
- CSR (Customer Service Representative)
- Web Application
- API
- Database