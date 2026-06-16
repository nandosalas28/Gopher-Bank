import { create } from 'zustand';
import { Account, Transaction, User } from './types';

export const API_BASE_URL = 'http://localhost:8080';

interface Store {
  accessToken: string | null;
  user: User | null;
  accounts: Account[] | null;
  transactions: Transaction[] | null;
  isFetching: boolean;
  isRefetching: boolean;
  isError: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
  fetchData: () => Promise<void>;
  refetchData: () => Promise<void>;
}

export const useStore = create<Store>((set) => ({
  user: null,
  accessToken: null,
  accounts: null,
  transactions: null,
  isFetching: false,
  isRefetching: false,
  isError: false,
  login: async (email, password) => {
    const response = await fetch(`${API_BASE_URL}/auth/login`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ email, password }),
    });

    if (!response.ok) {
      throw new Error('Login failed');
    }

    const data = await response.json();
    const payload = JSON.parse(atob(data.accessToken.split('.')[1]));

    const user: User = {
      id: payload.sub,
      email: payload.email,
      firstName: payload['first_name'],
      lastName: payload['last_name'],
      role: payload.role,
    };

    set({ user, accessToken: data.accessToken });
  },
  logout: () => {
    set({ user: null, accessToken: null, accounts: null, transactions: null });
  },
  fetchData: async () => {
    set({ isFetching: true });

    try {
      const accountsReq = fetch(`${API_BASE_URL}/users/me/accounts`, {
        headers: {
          Authorization: `Bearer ${useStore.getState().accessToken}`,
        },
      });

      const transactionsReq = fetch(
        `${API_BASE_URL}/users/me/recent-transactions`,
        {
          headers: {
            Authorization: `Bearer ${useStore.getState().accessToken}`,
          },
        },
      );

      const accountsRes = await accountsReq;
      const transactionsRes = await transactionsReq;

      if (!accountsRes.ok) {
        throw new Error('Failed to fetch accounts');
      }

      const { accounts } = await accountsRes.json();
      const { transactions } = await transactionsRes.json();

      setTimeout(() => {
        set({ accounts, transactions, isFetching: false, isError: false });
      }, 1000); // Simulate network delay
    } catch (error) {
      setTimeout(() => {
        set({ isError: true, isFetching: false });
      }, 1000); // Simulate network delay
    }
  },
  refetchData: async () => {
    set({ isRefetching: true });

    try {
      const accountsReq = fetch(`${API_BASE_URL}/users/me/accounts`, {
        headers: {
          Authorization: `Bearer ${useStore.getState().accessToken}`,
        },
      });

      const transactionsReq = fetch(
        `${API_BASE_URL}/users/me/recent-transactions`,
        {
          headers: {
            Authorization: `Bearer ${useStore.getState().accessToken}`,
          },
        },
      );

      const accountsRes = await accountsReq;
      const transactionsRes = await transactionsReq;

      if (!accountsRes.ok) {
        throw new Error('Failed to fetch accounts');
      }

      const { accounts } = await accountsRes.json();
      const { transactions } = await transactionsRes.json();

      setTimeout(() => {
        set({ accounts, transactions, isRefetching: false, isError: false });
      }, 1000); // Simulate network delay
    } catch (error) {
      setTimeout(() => {
        set({ isError: true, isRefetching: false });
      }, 1000); // Simulate network delay
    }
  },
}));
