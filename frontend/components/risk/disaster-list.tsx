import { Disaster, DisasterTypeLabels } from '@/types';
import { Card, CardContent } from '@/components/ui/card';

interface DisasterListProps {
  disasters: Disaster[];
  isLoading?: boolean;
}

export function DisasterList({ disasters, isLoading }: DisasterListProps) {
  if (isLoading) {
    return (
      <div className="space-y-4">
        {[1, 2, 3].map((i) => (
          <Card key={i}>
            <CardContent className="py-4">
              <div className="animate-pulse">
                <div className="h-5 bg-gray-200 rounded w-1/3 mb-2"></div>
                <div className="h-4 bg-gray-200 rounded w-2/3"></div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    );
  }

  if (disasters.length === 0) {
    return (
      <Card>
        <CardContent className="py-8 text-center text-gray-500">
          この地域では過去50年間に大きな災害は記録されていません。
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="space-y-4">
      {disasters.map((disaster) => (
        <Card key={disaster.id}>
          <CardContent className="py-4">
            <div className="flex items-start gap-4">
              <div className="flex-shrink-0 w-16 text-center">
                <span className="text-lg font-bold text-gray-900">{disaster.year}</span>
                <span className="block text-xs text-gray-500">年</span>
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2 mb-1">
                  <span className="inline-block px-2 py-0.5 text-xs font-medium bg-gray-100 text-gray-700 rounded">
                    {DisasterTypeLabels[disaster.type] || disaster.type}
                  </span>
                  <h3 className="font-semibold text-gray-900 truncate">{disaster.name}</h3>
                </div>
                <p className="text-sm text-gray-600">{disaster.damage}</p>
              </div>
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
