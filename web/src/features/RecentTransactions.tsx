import { ArrowDownRight, ArrowUpRight } from 'lucide-react';
import { Badge } from '../components/ui/Badge';
import { Card } from '../components/ui/Card';
import { EmptyState } from '../components/ui/EmptyState';
import { ErrorState } from '../components/ui/ErrorState';
import { Skeleton } from '../components/ui/Skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '../components/ui/Table';
import { useStore } from '../store';
import { TransactionType } from '../types';
import { formatCurrency, formatDate, formatTime } from '../utils';

export const RecentTransactions = () => {
  const {
    isFetching,
    isRefetching,
    isError,
    refetchData,
    accounts,
    transactions,
  } = useStore();

  const refetch = () => {
    refetchData();
  };

  if (isFetching || isRefetching) {
    return (
      <Card>
        <div className="p-6 space-y-4">
          {[1, 2, 3, 4].map((i) => (
            <div key={i} className="flex justify-between items-center py-2">
              <div className="flex items-center gap-4">
                <Skeleton className="h-10 w-10 rounded-full" />
                <div>
                  <Skeleton className="h-4 w-32 mb-2" />
                  <Skeleton className="h-3 w-20" />
                </div>
              </div>
              <Skeleton className="h-5 w-24" />
            </div>
          ))}
        </div>
      </Card>
    );
  }

  if (isError) {
    return (
      <ErrorState
        message="Could not load your transactions."
        onRetry={refetch}
      />
    );
  }

  if (!transactions?.length) {
    return (
      <Card>
        <EmptyState
          title="No recent transactions"
          description="You haven't made any transactions yet."
        />
      </Card>
    );
  }

  const getTransactionIcon = (type: TransactionType) => {
    switch (type) {
      case 'TRANSFER_IN':
        return <ArrowDownRight className="h-5 w-5 text-green-600" />;
      case 'TRANSFER_OUT':
        return <ArrowUpRight className="h-5 w-5 text-red-600" />;
      case 'DEPOSIT':
        return <ArrowDownRight className="h-5 w-5 text-blue-600" />;
      case 'WITHDRAWAL':
        return <ArrowUpRight className="h-5 w-5 text-orange-600" />;
    }
  };

  const getTransactionBadge = (type: TransactionType) => {
    switch (type) {
      case 'TRANSFER_IN':
        return <Badge variant="success">Transfer In</Badge>;
      case 'TRANSFER_OUT':
        return (
          <Badge variant="error" className="bg-red-100 text-red-700">
            Transfer Out
          </Badge>
        );
      case 'DEPOSIT':
        return <Badge variant="info">Deposit</Badge>;
      case 'WITHDRAWAL':
        return (
          <Badge variant="warning" className="bg-orange-100 text-orange-800">
            Withdrawal
          </Badge>
        );
    }
  };

  const getAccountName = (accountId: number) => {
    const account = accounts?.find((a) => a.id === accountId);
    return account ? `${account.accountNumber}` : 'Unknown';
  };

  return (
    <Card className="overflow-hidden">
      <Table>
        <TableHeader>
          <TableRow className="bg-slate-50">
            <TableHead className="w-[200px]">Transaction</TableHead>
            <TableHead className="md:table-cell">Account</TableHead>
            {/* <TableHead className="hidden lg:table-cell text-right">
              Balance After
            </TableHead> */}
            <TableHead className="text-right">Amount</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {transactions.slice(0, 10).map((tx) => (
            <TableRow key={tx.id}>
              <TableCell>
                <div className="flex items-center gap-3">
                  <div className="bg-slate-100 p-2 rounded-full hidden sm:block">
                    {getTransactionIcon(tx.type)}
                  </div>
                  <div>
                    <div className="font-medium text-slate-900 mb-1">
                      {getTransactionBadge(tx.type)}
                    </div>
                    <div className="text-xs text-slate-500">
                      {formatDate(tx.createdAt)} at {formatTime(tx.createdAt)}
                    </div>
                  </div>
                </div>
              </TableCell>
              <TableCell className="md:table-cell text-slate-600 font-mono text-sm px-0">
                {getAccountName(tx.accountId)}
              </TableCell>
              {/* <TableCell className="hidden lg:table-cell text-right text-slate-600">
                {formatCurrency(tx.balanceAfter)}
              </TableCell> */}
              <TableCell className="text-right font-semibold">
                <span
                  className={
                    tx.type === 'TRANSFER_IN' || tx.type === 'DEPOSIT'
                      ? 'text-green-600'
                      : 'text-slate-900'
                  }
                >
                  {tx.type === 'TRANSFER_IN' || tx.type === 'DEPOSIT'
                    ? '+'
                    : '-'}
                  {formatCurrency(tx.amount)}
                </span>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </Card>
  );
};
