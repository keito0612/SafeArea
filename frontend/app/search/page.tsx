import { Card, CardContent } from '@/components/ui/card';
import { SearchForm } from '@/components/search/search-form';

export default function SearchPage() {
  return (
    <div className="max-w-2xl mx-auto px-4 py-12">
      <div className="text-center mb-8">
        <h1 className="text-3xl font-bold text-gray-900 mb-4">災害リスク検索</h1>
        <p className="text-gray-600">
          調べたい場所の住所を入力してください。
          <br />
          都道府県から番地まで入力するとより正確な結果が得られます。
        </p>
      </div>

      <Card>
        <CardContent className="py-6">
          <SearchForm />
        </CardContent>
      </Card>

      <div className="mt-8 text-center text-sm text-gray-500">
        <p className="mb-2">入力例:</p>
        <ul className="space-y-1">
          <li>東京都江東区豊洲1丁目</li>
          <li>神奈川県横浜市中区日本大通1</li>
          <li>大阪府大阪市北区中之島1-1-1</li>
        </ul>
      </div>
    </div>
  );
}
