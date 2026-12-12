import Link from 'next/link';

export function Footer() {
  const currentYear = new Date().getFullYear();

  return (
    <footer className="bg-gray-50 border-t border-gray-200">
      <div className="max-w-4xl mx-auto px-4 py-8">
        <div className="flex flex-col md:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <span className="text-xl">🛡️</span>
            <span className="font-semibold text-gray-900">SafeArea</span>
          </div>
          <nav className="flex items-center gap-6 text-sm">
            <Link href="/terms" className="text-gray-500 hover:text-gray-700">
              利用規約
            </Link>
            <Link href="/privacy" className="text-gray-500 hover:text-gray-700">
              プライバシーポリシー
            </Link>
          </nav>
        </div>
        <div className="mt-6 text-center text-sm text-gray-500">
          &copy; {currentYear} SafeArea. All rights reserved.
        </div>
        <div className="mt-2 text-center text-xs text-gray-400">
          データ出典: 国土地理院、気象庁、内閣府、J-SHIS
        </div>
      </div>
    </footer>
  );
}
