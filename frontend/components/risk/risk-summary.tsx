import { SearchResult, RiskLevelLabels } from '@/types';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import { getRiskLevelColor } from '@/lib/utils';

interface RiskSummaryProps {
  result: SearchResult;
}

export function RiskSummary({ result }: RiskSummaryProps) {
  const riskLevelVariant = result.overall_risk as 'high' | 'medium' | 'low' | 'none';

  return (
    <Card className={`border-2 ${getRiskLevelColor(result.overall_risk)}`}>
      <CardContent className="py-6">
        <div className="text-center">
          <p className="text-sm text-gray-500 mb-2">総合リスク</p>
          <p className="text-3xl font-bold mb-4">
            {RiskLevelLabels[result.overall_risk] || '不明'}
          </p>
          {result.tags && result.tags.length > 0 && (
            <div className="flex flex-wrap justify-center gap-2">
              {result.tags.map((tag) => (
                <Badge key={tag} variant={riskLevelVariant}>
                  {tag}
                </Badge>
              ))}
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
