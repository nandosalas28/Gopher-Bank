import { Wallet } from 'lucide-react';
import { useEffect } from 'react';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from '../components/ui/Card';
import { EmptyState } from '../components/ui/EmptyState';
import { ErrorState } from '../components/ui/ErrorState';
import { Skeleton } from '../components/ui/Skeleton';
import { useStore } from '../store';
import { AccountStatus } from '../types';
import { formatCurrency } from '../utils';

interface AccountsListProps {
  onViewTransactions: (accountId: number) => void;
}

export const AccountsList = ({ onViewTransactions }: AccountsListProps) => {
  const {
    accounts,
    refetchData,
    fetchData,
    isFetching,
    isError,
    isRefetching,
  } = useStore();

  const refetch = () => {
    refetchData();
  };

  useEffect(() => {
    fetchData();
  }, []);

  if (isFetching || isRefetching) {
    return (
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {[1, 2].map((i) => (
          <Card key={i} className="animate-pulse h-70">
            <CardHeader className="pb-2">
              <Skeleton className="h-5 w-32 mb-2" />
              <Skeleton className="h-4 w-24" />
            </CardHeader>
            <CardContent>
              <div className="h-8 w-40 mb-2" />
              <Skeleton className="h-10 w-full" />
            </CardContent>
            <CardFooter>
              <Skeleton className="h-8 w-40" />
            </CardFooter>
          </Card>
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <ErrorState message="Could not load your accounts." onRetry={refetch} />
    );
  }

  if (!accounts?.length) {
    return (
      <EmptyState
        title="No accounts found"
        description="You don't have any accounts set up yet."
      />
    );
  }

  const getStatusBadge = (status: AccountStatus) => {
    switch (status) {
      case 'ACTIVE':
        return <Badge variant="success">Active</Badge>;
      case 'BLOCKED':
        return <Badge variant="error">Blocked</Badge>;
      case 'FROZEN':
        return <Badge variant="warning">Frozen</Badge>;
      default:
        return <Badge>{status}</Badge>;
    }
  };

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
      {accounts.map((account) => (
        <Card
          key={account.id}
          className="h-70 overflow-hidden bg-white/50 backdrop-blur-sm border-slate-200 shadow-sm hover:shadow-md transition-shadow"
        >
          <CardHeader className="pb-2 flex flex-row items-center justify-between border-b border-slate-100 bg-slate-50/50">
            <div>
              <CardTitle className="text-lg flex items-center gap-2">
                <Wallet className="h-5 w-5 text-blue-600" />

                {account.type === 'CHECKING'
                  ? 'Checking Account'
                  : 'External Account'}
              </CardTitle>
              <p className="font-mono text-sm text-slate-500 mt-1">
                {account.accountNumber}
              </p>
            </div>
            {getStatusBadge(account.status)}
          </CardHeader>
          <CardContent className="pt-6">
            <div className="text-3xl font-bold text-slate-900 tracking-tight">
              {formatCurrency(account.balance)}
            </div>
            <p className="text-sm text-slate-500 mt-1">Available balance</p>

            {account.status !== 'ACTIVE' && account.statusMessage && (
              <div className="mt-4 p-3 bg-amber-50 text-amber-800 text-sm rounded-md border border-amber-200">
                {account.statusMessage}
              </div>
            )}
          </CardContent>
          <CardFooter className="bg-slate-50/30 pt-4 pb-4">
            <Button
              variant="outline"
              className="w-full bg-white"
              onClick={() => onViewTransactions(account.id)}
            >
              View Transactions
            </Button>
          </CardFooter>
        </Card>
      ))}
    </div>
  );
};
