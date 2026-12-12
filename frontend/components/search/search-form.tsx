'use client';

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useRouter } from 'next/navigation';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

const searchSchema = z.object({
  address: z
    .string()
    .min(1, '住所を入力してください')
    .min(2, '2文字以上で入力してください'),
});

type SearchFormData = z.infer<typeof searchSchema>;

interface SearchFormProps {
  defaultAddress?: string;
  onSearch?: (address: string) => void;
}

export function SearchForm({ defaultAddress = '', onSearch }: SearchFormProps) {
  const router = useRouter();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SearchFormData>({
    resolver: zodResolver(searchSchema),
    defaultValues: {
      address: defaultAddress,
    },
  });

  const onSubmit = (data: SearchFormData) => {
    if (onSearch) {
      onSearch(data.address);
    } else {
      const encodedAddress = encodeURIComponent(data.address);
      router.push(`/search/results?address=${encodedAddress}`);
    }
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="w-full">
      <div className="flex flex-col sm:flex-row gap-3">
        <div className="flex-1">
          <Input
            {...register('address')}
            placeholder="住所を入力（例: 東京都江東区豊洲）"
            error={errors.address?.message}
            className="w-full"
          />
        </div>
        <Button type="submit" isLoading={isSubmitting} className="whitespace-nowrap">
          検索
        </Button>
      </div>
    </form>
  );
}
