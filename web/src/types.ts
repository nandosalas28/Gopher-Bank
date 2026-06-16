export type Role = 'CLIENT' | 'EXECUTIVE' | 'ADMIN';

export type AccountStatus = 'ACTIVE' | 'BLOCKED' | 'FROZEN' | 'CLOSED';

export type AccountType = 'CHECKING' | 'CHECKING_EXTERNAL';

export type TransactionType =
  | 'TRANSFER_IN'
  | 'TRANSFER_OUT'
  | 'DEPOSIT'
  | 'WITHDRAWAL';

export interface User {
  id: string;
  email: string;
  firstName: string;
  lastName: string;
  role: Role;
}

export interface Account {
  id: number;
  accountNumber: string;
  balance: number;
  status: AccountStatus;
  statusMessage?: string;
  type: AccountType;
}

export interface Transaction {
  id: number;
  accountId: number;
  type: TransactionType;
  amount: number;
  balanceBefore: number;
  balanceAfter: number;
  createdAt: string;
}

export interface TransferRequest {
  originAccountId: number;
  destinationAccountNumber: string;
  amountCents: number;
  concept: string;
}
