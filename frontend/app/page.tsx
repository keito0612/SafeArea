import Link from 'next/link';
import { Button } from '@/components/ui/button';

export default function Home() {
  return (
    <div className="flex flex-col">
      {/* Hero Section */}
      <section className="bg-gradient-to-b from-blue-50 to-white py-20">
        <div className="max-w-4xl mx-auto px-4 text-center">
          <h1 className="text-4xl md:text-5xl font-bold text-gray-900 mb-6">
            引っ越し前に、
            <br />
            <span className="text-blue-600">災害リスク</span>を確認。
          </h1>
          <p className="text-lg md:text-xl text-gray-600 mb-8 max-w-2xl mx-auto">
            住所を入力するだけで、洪水・地震・土砂災害などのリスクが一目でわかります。
            安心できる住まい選びをサポートします。
          </p>
          <Link href="/search">
            <Button size="lg" className="text-lg px-8">
              今すぐ調べる
            </Button>
          </Link>
        </div>
      </section>

      {/* Features Section */}
      <section className="py-16 bg-white">
        <div className="max-w-4xl mx-auto px-4">
          <h2 className="text-2xl md:text-3xl font-bold text-center text-gray-900 mb-12">
            SafeAreaでできること
          </h2>
          <div className="grid md:grid-cols-3 gap-8">
            <div className="text-center">
              <div className="text-4xl mb-4">🔍</div>
              <h3 className="text-lg font-semibold mb-2">簡単検索</h3>
              <p className="text-gray-600">
                住所を入力するだけで、その地域の災害リスクを即座に表示します。
              </p>
            </div>
            <div className="text-center">
              <div className="text-4xl mb-4">📊</div>
              <h3 className="text-lg font-semibold mb-2">5種類のリスク</h3>
              <p className="text-gray-600">
                地震・液状化・洪水・土砂災害・津波の5つの災害リスクを総合評価。
              </p>
            </div>
            <div className="text-center">
              <div className="text-4xl mb-4">📜</div>
              <h3 className="text-lg font-semibold mb-2">災害履歴</h3>
              <p className="text-gray-600">
                過去50年間の災害履歴から、その地域で実際に起きた被害を確認できます。
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Risk Types Section */}
      <section className="py-16 bg-gray-50">
        <div className="max-w-4xl mx-auto px-4">
          <h2 className="text-2xl md:text-3xl font-bold text-center text-gray-900 mb-12">
            確認できる災害リスク
          </h2>
          <div className="space-y-4">
            {[
              {
                icon: '🌋',
                title: '地震',
                description: '30年以内の地震発生確率から危険度を判定',
              },
              {
                icon: '💧',
                title: '液状化',
                description: '地盤の液状化リスクをPL値から判定',
              },
              {
                icon: '🌊',
                title: '洪水',
                description: '浸水想定区域と想定浸水深を確認',
              },
              {
                icon: '⛰️',
                title: '土砂災害',
                description: '土砂災害警戒区域・特別警戒区域を確認',
              },
              {
                icon: '🌊',
                title: '津波',
                description: '津波浸水想定区域と想定浸水深を確認',
              },
            ].map((risk) => (
              <div
                key={risk.title}
                className="flex items-center gap-4 bg-white rounded-lg p-4 shadow-sm"
              >
                <span className="text-3xl">{risk.icon}</span>
                <div>
                  <h3 className="font-semibold text-gray-900">{risk.title}</h3>
                  <p className="text-sm text-gray-600">{risk.description}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className="py-16 bg-blue-600">
        <div className="max-w-4xl mx-auto px-4 text-center">
          <h2 className="text-2xl md:text-3xl font-bold text-white mb-6">
            安心できる住まい選びを始めましょう
          </h2>
          <p className="text-blue-100 mb-8">
            無料で何度でもお使いいただけます
          </p>
          <Link href="/search">
            <Button
              variant="outline"
              size="lg"
              className="text-lg px-8 bg-white text-blue-600 hover:bg-blue-50"
            >
              災害リスクを調べる
            </Button>
          </Link>
        </div>
      </section>
    </div>
  );
}
