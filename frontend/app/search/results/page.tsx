import { Suspense } from 'react';
import { Spinner } from '@/components/ui/spinner';
import { SearchResultsContent } from './content';

export default function SearchResultsPage() {
  return (
    <Suspense
      fallback={
        <div className="py-20">
          <Spinner size="lg" className="mb-4" />
          <p className="text-center text-gray-500">読み込み中...</p>
        </div>
      }
    >
      <SearchResultsContent />
    </Suspense>
  );
}
