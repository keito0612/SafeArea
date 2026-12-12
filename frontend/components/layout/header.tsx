import Link from 'next/link';

export function Header() {
  return (
    <header className="bg-white border-b border-gray-200">
      <div className="max-w-4xl mx-auto px-4 py-4 flex items-center justify-between">
        <Link href="/" className="flex items-center gap-2">
          <span className="text-2xl">🛡️</span>
          <span className="text-xl font-bold text-gray-900">SafeArea</span>
        </Link>
        <nav className="flex items-center gap-4">
          <Link
            href="/search"
            className="text-gray-600 hover:text-gray-900 transition-colors"
          >
            検索
          </Link>
        </nav>
      </div>
    </header>
  );
}
