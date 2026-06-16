import { RefreshCw, Send } from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/ui/Button';
import { Skeleton } from '../components/ui/Skeleton';
import { useStore } from '../store';
import { formatCurrency } from '../utils';
import { AccountsList } from './AccountsList';
import { AccountTransactionsModal } from './AccountTransactionsModal';
import { RecentTransactions } from './RecentTransactions';
import { TransferModal } from './TransferModal';

export const DashboardView = () => {
  const { user, isRefetching, isFetching, refetchData, accounts, isError } =
    useStore();
  const [isTransferModalOpen, setIsTransferModalOpen] = useState(false);
  const [selectedAccountId, setSelectedAccountId] = useState<number | null>(
    null,
  );

  const handleRefresh = async () => {
    refetchData();
  };

  const totalBalance =
    accounts?.reduce((sum, account) => sum + account.balance, 0) || 0;

  return (
    <div className="space-y-8">
      {/* Welcome & Balance Section */}
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 mb-1">
            Welcome back, {user?.firstName}!
          </h1>
          <p className="text-slate-500">
            Here's what's happening with your accounts today.
          </p>
        </div>

        <div className="bg-white px-6 py-4 rounded-xl border border-slate-200 shadow-sm flex items-center gap-6">
          <div>
            <div className="text-sm font-medium text-slate-500 mb-1">
              Total Balance
            </div>
            {isRefetching || isFetching ? (
              <Skeleton className="h-8 w-32" />
            ) : (
              <div className="h-8 text-3xl font-bold text-slate-900 tracking-tight">
                {isError ? '$X,XXX.XX' : formatCurrency(totalBalance)}
              </div>
            )}
          </div>

          <div className="h-10 w-px bg-slate-200 hidden sm:block"></div>

          <div className="flex gap-2">
            <Button
              onClick={() => setIsTransferModalOpen(true)}
              className="gap-2"
              disabled={isRefetching || isFetching || isError}
            >
              <Send className="h-4 w-4" />
              <span className="hidden sm:inline-block">Transfer Money</span>
              <span className="sm:hidden">Transfer</span>
            </Button>
            <Button
              variant="outline"
              onClick={handleRefresh}
              disabled={isRefetching || isFetching}
              className="px-3"
              aria-label="Refresh data"
            >
              <RefreshCw
                className={`h-4 w-4 ${isRefetching || isFetching ? 'animate-spin' : ''}`}
              />
            </Button>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-3 gap-8">
        <div className="xl:col-span-2 space-y-6">
          <div className="flex items-center justify-between">
            <h2 className="text-xl font-bold text-slate-900">Your Accounts</h2>
          </div>
          <AccountsList onViewTransactions={setSelectedAccountId} />
        </div>

        <div className="space-y-6">
          <div className="flex items-center justify-between">
            <h2 className="text-xl font-bold text-slate-900">
              Recent Transactions
            </h2>
          </div>
          <RecentTransactions />
        </div>
      </div>

      {accounts && (
        <TransferModal
          isOpen={isTransferModalOpen}
          onClose={() => setIsTransferModalOpen(false)}
          accounts={accounts}
        />
      )}

      <AccountTransactionsModal
        accountId={selectedAccountId}
        onClose={() => setSelectedAccountId(null)}
      />
    </div>
  );
};
