import { Loader2 } from 'lucide-react';
import { cn } from '../../utils';

export const Spinner = ({ className }: { className?: string }) => {
  return (
    <Loader2 className={cn('h-6 w-6 animate-spin text-blue-600', className)} />
  );
};

export const FullPageSpinner = () => (
  <div className="flex h-screen w-screen items-center justify-center bg-slate-50">
    <Spinner className="h-10 w-10" />
  </div>
);
