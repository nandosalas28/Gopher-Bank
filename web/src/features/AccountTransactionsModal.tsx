import { useEffect, useState } from 'react';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Modal } from '../components/ui/Modal';
import { Spinner } from '../components/ui/Spinner';
import { API_BASE_URL, useStore } from '../store';
import { Transaction } from '../types';
import { formatCurrency, formatDate, formatTime } from '../utils';

interface AccountTransactionsModalProps {
  accountId: number | null;
  onClose: () => void;
}

export const AccountTransactionsModal = ({
  accountId,
  onClose,
}: AccountTransactionsModalProps) => {
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [isFetching, setIsFetching] = useState(false);
  const [isFetchingMore, setIsFetchingMore] = useState(false);
  const [cursor, setCursor] = useState<number | null>(null);

  const limit = 10;

  const fetchData = async () => {
    setIsFetching(true);

    try {
      const res = await fetch(
        `${API_BASE_URL}/accounts/${accountId}/transactions?limit=${limit}`,
        {
          headers: {
            Authorization: `Bearer ${useStore.getState().accessToken}`,
          },
        },
      );

      if (!res.ok) {
        throw new Error('Failed to fetch accounts');
      }

      const { transactions } = await res.json();

      setTimeout(() => {
        setTransactions(transactions);
        setCursor(transactions[transactions.length - 1].id);
        setIsFetching(false);
      }, 1000);
    } catch (err) {
      setTimeout(() => {
        setIsFetching(false);
        alert('Something went wrong, try again later!');
      }, 1000);
    }
  };

  const fetchMore = async () => {
    setIsFetchingMore(true);

    try {
      const res = await fetch(
        `${API_BASE_URL}/accounts/${accountId}/transactions?cursor=${cursor}&limit=${limit}`,
        {
          headers: {
            Authorization: `Bearer ${useStore.getState().accessToken}`,
          },
        },
      );

      if (!res.ok) {
        throw new Error('Failed to fetch accounts');
      }

      const { transactions } = await res.json();

      setTimeout(() => {
        setTransactions((current) => [...current, ...transactions]);
        setIsFetchingMore(false);

        if (transactions.length > 0) {
          setCursor(transactions[transactions.length - 1].id);
        } else {
          setCursor(null);
        }
      }, 1000);
    } catch (err) {
      setTimeout(() => {
        setIsFetchingMore(false);
        alert('Something went wrong, try again later!');
      }, 1000);
    }
  };

  useEffect(() => {
    if (accountId) {
      fetchData();
    }
  }, [accountId]);

  return (
    <Modal isOpen={!!accountId} onClose={onClose} title="Account Transactions">
      {isFetching ? (
        <div className="flex justify-center p-8">
          <Spinner />
        </div>
      ) : transactions.length === 0 ? (
        <div className="text-center p-8 text-slate-500">
          No transactions for this account.
        </div>
      ) : (
        <div className="space-y-4">
          {transactions.map((tx) => (
            <div
              key={tx.id}
              className="flex justify-between items-center p-4 border rounded-lg border-slate-200"
            >
              <div>
                <div className="flex items-center gap-2 mb-1">
                  <Badge
                    variant={
                      tx.type === 'TRANSFER_IN' || tx.type === 'DEPOSIT'
                        ? 'success'
                        : 'default'
                    }
                  >
                    {tx.type.replace('_', ' ')}
                  </Badge>
                  <span className="font-semibold text-slate-900">
                    {tx.type === 'TRANSFER_IN' || tx.type === 'DEPOSIT'
                      ? '+'
                      : '-'}
                    {formatCurrency(tx.amount)}
                  </span>
                </div>
                <div className="text-xs text-slate-500">
                  {formatDate(tx.createdAt)} at {formatTime(tx.createdAt)}
                </div>
              </div>
              <div className="text-right text-sm">
                <div className="text-slate-500">Balance After</div>
                <div className="font-medium text-slate-900">
                  {formatCurrency(tx.balanceAfter)}
                </div>
              </div>
            </div>
          ))}

          {cursor !== null ? (
            <div className="pt-4 pb-2 flex justify-center">
              <Button
                variant="outline"
                onClick={fetchMore}
                isLoading={isFetchingMore}
                disabled={isFetchingMore}
              >
                Load More Transactions
              </Button>
            </div>
          ) : (
            <div className="pt-4 pb-2 flex justify-center">
              <Button
                variant="outline"
                // onClick={fetchMore}
                // isLoading={isFetchingMore}
                disabled={true}
              >
                No more transactions
              </Button>
            </div>
          )}
        </div>
      )}
    </Modal>
  );
};
