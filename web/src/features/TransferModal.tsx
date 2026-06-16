import { zodResolver } from '@hookform/resolvers/zod';
import { useEffect, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { z } from 'zod';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Modal } from '../components/ui/Modal';
import { Select } from '../components/ui/Select';
import { API_BASE_URL, useStore } from '../store';
import { Account } from '../types';
import { formatCurrency } from '../utils';

const transferSchema = z
  .object({
    originAccountId: z.string().min(1, 'Please select an origin account'),
    destinationAccountNumber: z
      .string()
      .nonempty("Beneficiary account can't be empty!"),
    amount: z.number().positive('Amount must be greater than zero'),
    concept: z.string().min(1, 'Concept is required'),
  })
  .refine((data) => data.originAccountId !== data.destinationAccountNumber, {
    message: 'Origin and destination accounts must be different',
    path: ['destinationAccountNumber'], // attach error to this field
  });

type TransferFormValues = z.infer<typeof transferSchema>;

interface TransferModalProps {
  isOpen: boolean;
  onClose: () => void;
  accounts: Account[];
}

export const TransferModal = ({
  isOpen,
  onClose,
  accounts,
}: TransferModalProps) => {
  const {
    register,
    handleSubmit,
    control,
    reset,
    formState: { errors },
  } = useForm<TransferFormValues>({
    resolver: zodResolver(transferSchema),
    defaultValues: { amount: 0, concept: 'Pa que lo vea el SAT' },
  });
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [errorMessage, setErrorMessaage] = useState<null | string>(null);

  useEffect(() => {
    if (isOpen) reset();
  }, [isOpen, reset]);

  const activeAccounts = accounts.filter((a) => a.status === 'ACTIVE');

  const accountOptions = activeAccounts.map((a) => ({
    value: a.accountNumber,
    label: `${a.accountNumber} - ${formatCurrency(a.balance)}`,
  }));

  const handleClose = () => {
    if (!isSubmitting) {
      onClose();
    }
  };

  const onSubmit = async (data: TransferFormValues) => {
    setIsSubmitting(true);

    try {
      const reqBody = {
        fromAccount: data.originAccountId,
        toAccount: data.destinationAccountNumber,
        amount: (data.amount * 100) as number,
        reference: data.concept,
      };

      const res = await fetch(`${API_BASE_URL}/wire-transfers`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${useStore.getState().accessToken}`,
          Channel: 'web',
        },
        body: JSON.stringify(reqBody),
      });

      if (res.ok) {
        setTimeout(() => {
          alert('Trasfer has been submitted correctly and is being processed!');
          setIsSubmitting(false);
          onClose();
        }, 1000);
      } else {
        const d = await res.json();

        console.log(d);
      }
    } catch (error) {
      console.log(error);

      setTimeout(() => {
        setIsSubmitting(false);
        setErrorMessaage('Something went wrong, try again later!');
      }, 1000);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={handleClose} title="Transfer Money">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4 m-2">
        {errorMessage !== null && (
          <div className="bg-red-50 text-red-600 p-3 rounded-md text-sm border border-red-200">
            {errorMessage || 'Failed to transfer money'}
          </div>
        )}

        <Select
          label="Origin Account"
          options={accountOptions}
          error={errors.originAccountId?.message}
          {...register('originAccountId')}
        />

        <Input
          label="Destination Account Number"
          placeholder="e.g. 100020003000"
          error={errors.destinationAccountNumber?.message}
          {...register('destinationAccountNumber')}
        />

        <Controller
          name="amount"
          control={control}
          render={({ field }) => (
            <Input
              label="Amount ($)"
              type="number"
              step="0.01"
              min="0.01"
              placeholder="0.00"
              error={errors.amount?.message}
              onChange={(e) => field.onChange(e.target.valueAsNumber)}
              value={field.value || ''}
            />
          )}
        />

        <Input
          label="Concept"
          placeholder="e.g. Rent payment"
          error={errors.concept?.message}
          {...register('concept')}
        />

        <div className="flex gap-4 pt-4">
          <Button
            type="button"
            variant="outline"
            className="flex-1"
            onClick={onClose}
            disabled={isSubmitting}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            className="flex-1"
            isLoading={isSubmitting}
            disabled={isSubmitting}
          >
            Submit Transfer
          </Button>
        </div>
      </form>
    </Modal>
  );
};
