'use client';

import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import dynamic from 'next/dynamic';
import { useSearch } from '@/hooks/use-search';
import { useDisasterHistory } from '@/hooks/use-disaster-history';
import { SearchForm } from '@/components/search/search-form';
import { RiskSummary } from '@/components/risk/risk-summary';
import { RiskCard } from '@/components/risk/risk-card';
import { DisasterList } from '@/components/risk/disaster-list';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs';
import { Spinner } from '@/components/ui/spinner';
import { Card, CardContent } from '@/components/ui/card';

// HazardMapはクライアントサイドのみでレンダリング
const HazardMap = dynamic(
  () => import('@/components/map/hazard-map').then((mod) => mod.HazardMap),
  {
    ssr: false,
    loading: () => (
      <Card>
        <CardContent className="h-[300px] flex items-center justify-center">
          <Spinner />
        </CardContent>
      </Card>
    ),
  }
);

export function SearchResultsContent() {
  const searchParams = useSearchParams();
  const address = searchParams.get('address');

  const { data: searchResult, isLoading, error } = useSearch(address);
  const {
    data: disasters,
    isLoading: isLoadingDisasters,
  } = useDisasterHistory(address);

  if (!address) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-12 text-center">
        <p className="text-gray-600 mb-4">住所を入力してください</p>
        <Link href="/search" className="text-blue-600 hover:underline">
          検索ページへ戻る
        </Link>
      </div>
    );
  }

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      {/* 検索フォーム */}
      <div className="mb-8">
        <SearchForm defaultAddress={address} />
      </div>

      {/* ローディング */}
      {isLoading && (
        <div className="py-20">
          <Spinner size="lg" className="mb-4" />
          <p className="text-center text-gray-500">災害リスクを検索中...</p>
        </div>
      )}

      {/* エラー */}
      {error && (
        <Card>
          <CardContent className="py-8 text-center">
            <p className="text-red-600 mb-4">{error.message}</p>
            <Link href="/search" className="text-blue-600 hover:underline">
              検索ページへ戻る
            </Link>
          </CardContent>
        </Card>
      )}

      {/* 検索結果 */}
      {searchResult && (
        <div className="space-y-6">
          {/* 住所表示 */}
          <div>
            <h1 className="text-xl font-bold text-gray-900">{searchResult.address}</h1>
          </div>

          {/* 総合リスク */}
          <RiskSummary result={searchResult} />

          {/* タブ */}
          <Tabs defaultValue="details">
            <TabsList>
              <TabsTrigger value="details">詳細</TabsTrigger>
              <TabsTrigger value="history">
                災害履歴
                {searchResult.disaster_history_count > 0 && (
                  <span className="ml-1 text-xs bg-gray-200 text-gray-700 px-1.5 py-0.5 rounded-full">
                    {searchResult.disaster_history_count}
                  </span>
                )}
              </TabsTrigger>
            </TabsList>

            {/* 詳細タブ */}
            <TabsContent value="details">
              <div className="space-y-4">
                {searchResult.risks && searchResult.risks.length > 0 ? (
                  searchResult.risks.map((risk) => (
                    <RiskCard key={risk.type} risk={risk} />
                  ))
                ) : (
                  <Card>
                    <CardContent className="py-8 text-center text-gray-500">
                      リスク情報はありません
                    </CardContent>
                  </Card>
                )}

                {/* 地図 */}
                <HazardMap
                  coordinates={searchResult.coordinates}
                  address={searchResult.address}
                />
              </div>
            </TabsContent>

            {/* 災害履歴タブ */}
            <TabsContent value="history">
              <DisasterList
                disasters={disasters || []}
                isLoading={isLoadingDisasters}
              />
            </TabsContent>
          </Tabs>
        </div>
      )}
    </div>
  );
}
