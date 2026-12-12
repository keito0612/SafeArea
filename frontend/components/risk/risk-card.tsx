import { RiskItem, RiskTypeLabels, RiskTypeIcons, RiskLevelLabels } from '@/types';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';

interface RiskCardProps {
  risk: RiskItem;
}

export function RiskCard({ risk }: RiskCardProps) {
  const icon = RiskTypeIcons[risk.type] || '⚠️';
  const label = RiskTypeLabels[risk.type] || risk.type;
  const levelLabel = RiskLevelLabels[risk.level] || risk.level;
  const badgeVariant = risk.level as 'high' | 'medium' | 'low' | 'none';

  return (
    <Card>
      <CardContent className="py-4">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-3">
            <span className="text-2xl">{icon}</span>
            <div>
              <h3 className="font-semibold text-gray-900">{label}</h3>
              <p className="text-sm text-gray-600 mt-1">{risk.description}</p>
            </div>
          </div>
          <Badge variant={badgeVariant}>{levelLabel}リスク</Badge>
        </div>
      </CardContent>
    </Card>
  );
}
