'use client';

import { useEffect, useRef, useState } from 'react';
import 'leaflet/dist/leaflet.css';
import { Coordinates } from '@/types';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';

interface HazardMapProps {
  coordinates: Coordinates;
  address: string;
}

// ハザードマップレイヤーの定義
const HAZARD_LAYERS = {
  flood: {
    name: '洪水浸水想定区域',
    url: 'https://disaportaldata.gsi.go.jp/raster/01_flood_l2_shinsuishin_data/{z}/{x}/{y}.png',
    opacity: 0.7,
    legend: [
      { color: '#F7F5A9', label: '0.5m未満' },
      { color: '#FFD88A', label: '0.5〜3m' },
      { color: '#FF9C66', label: '3〜5m' },
      { color: '#FF6B6B', label: '5〜10m' },
      { color: '#DC3545', label: '10m以上' },
    ],
  },
  tsunami: {
    name: '津波浸水想定区域',
    url: 'https://disaportaldata.gsi.go.jp/raster/04_tsunami_newlegend_data/{z}/{x}/{y}.png',
    opacity: 0.7,
    legend: [
      { color: '#FFFF00', label: '0.3m未満' },
      { color: '#FFD700', label: '0.3〜1m' },
      { color: '#FFA500', label: '1〜2m' },
      { color: '#FF6347', label: '2〜5m' },
      { color: '#DC143C', label: '5m以上' },
    ],
  },
  landslide: {
    name: '土砂災害警戒区域',
    url: 'https://disaportaldata.gsi.go.jp/raster/05_dosekiryukeikaikuiki/{z}/{x}/{y}.png',
    opacity: 0.7,
    legend: [
      { color: '#FFFF00', label: '警戒区域' },
      { color: '#FF0000', label: '特別警戒区域' },
    ],
  },
  steepSlope: {
    name: '急傾斜地崩壊危険区域',
    url: 'https://disaportaldata.gsi.go.jp/raster/05_kyukeishakeikaikuiki/{z}/{x}/{y}.png',
    opacity: 0.7,
    legend: [
      { color: '#FFFF00', label: '警戒区域' },
      { color: '#FF0000', label: '特別警戒区域' },
    ],
  },
};

type HazardLayerKey = keyof typeof HAZARD_LAYERS;

export function HazardMap({ coordinates, address }: HazardMapProps) {
  const mapContainerRef = useRef<HTMLDivElement>(null);
  const mapInstanceRef = useRef<L.Map | null>(null);
  const hazardLayersRef = useRef<Record<string, L.TileLayer>>({});
  const isInitializedRef = useRef(false);
  const [isLoading, setIsLoading] = useState(true);
  const [activeLayers, setActiveLayers] = useState<Set<HazardLayerKey>>(() => new Set<HazardLayerKey>(['flood']));

  // レイヤーの切り替え
  const toggleLayer = (layerKey: HazardLayerKey) => {
    setActiveLayers((prev) => {
      const newSet = new Set<HazardLayerKey>(prev);
      if (newSet.has(layerKey)) {
        newSet.delete(layerKey);
      } else {
        newSet.add(layerKey);
      }
      return newSet;
    });
  };

  // レイヤーの表示/非表示を更新
  useEffect(() => {
    if (!mapInstanceRef.current) return;

    Object.entries(hazardLayersRef.current).forEach(([key, layer]) => {
      if (activeLayers.has(key as HazardLayerKey)) {
        if (!mapInstanceRef.current!.hasLayer(layer)) {
          layer.addTo(mapInstanceRef.current!);
        }
      } else {
        if (mapInstanceRef.current!.hasLayer(layer)) {
          mapInstanceRef.current!.removeLayer(layer);
        }
      }
    });
  }, [activeLayers]);

  useEffect(() => {
    if (isInitializedRef.current) return;
    if (typeof window === 'undefined' || !mapContainerRef.current) return;

    const container = mapContainerRef.current as HTMLDivElement & { _leaflet_id?: number };
    if (container._leaflet_id) return;

    isInitializedRef.current = true;

    const initMap = async () => {
      const L = (await import('leaflet')).default;

      if (!mapContainerRef.current) {
        isInitializedRef.current = false;
        return;
      }

      const containerCheck = mapContainerRef.current as HTMLDivElement & { _leaflet_id?: number };
      if (containerCheck._leaflet_id) {
        isInitializedRef.current = false;
        return;
      }

      try {
        const map = L.map(mapContainerRef.current, {
          center: [coordinates.lat, coordinates.lng],
          zoom: 15,
          scrollWheelZoom: false,
        });

        mapInstanceRef.current = map;

        // ベースマップ（国土地理院標準地図）
        const baseUrl =
          process.env.NEXT_PUBLIC_MAP_TILE_URL ||
          'https://cyberjapandata.gsi.go.jp/xyz/std/{z}/{x}/{y}.png';

        L.tileLayer(baseUrl, {
          attribution:
            '<a href="https://maps.gsi.go.jp/development/ichiran.html" target="_blank">国土地理院</a>',
        }).addTo(map);

        // ハザードマップレイヤーを作成
        Object.entries(HAZARD_LAYERS).forEach(([key, config]) => {
          const layer = L.tileLayer(config.url, {
            opacity: config.opacity,
            attribution: '国土交通省ハザードマップポータル',
          });
          hazardLayersRef.current[key] = layer;

          // デフォルトでアクティブなレイヤーを追加
          if (activeLayers.has(key as HazardLayerKey)) {
            layer.addTo(map);
          }
        });

        // マーカーを追加
        const icon = L.icon({
          iconUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon.png',
          iconRetinaUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon-2x.png',
          shadowUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-shadow.png',
          iconSize: [25, 41],
          iconAnchor: [12, 41],
          popupAnchor: [1, -34],
          shadowSize: [41, 41],
        });

        L.marker([coordinates.lat, coordinates.lng], { icon })
          .addTo(map)
          .bindPopup(address)
          .openPopup();

        setIsLoading(false);
      } catch (error) {
        console.error('Map initialization error:', error);
        isInitializedRef.current = false;
      }
    };

    initMap();

    return () => {
      if (mapInstanceRef.current) {
        mapInstanceRef.current.off();
        mapInstanceRef.current.remove();
        mapInstanceRef.current = null;
      }
      hazardLayersRef.current = {};
      isInitializedRef.current = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [coordinates.lat, coordinates.lng, address]);

  // 現在アクティブなレイヤーの凡例を取得
  const getActiveLegend = () => {
    const legends: { name: string; items: { color: string; label: string }[] }[] = [];
    activeLayers.forEach((key) => {
      const layer = HAZARD_LAYERS[key];
      if (layer) {
        legends.push({ name: layer.name, items: layer.legend });
      }
    });
    return legends;
  };

  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle>ハザードマップ</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        {/* レイヤー切り替えボタン */}
        <div className="flex flex-wrap gap-2">
          {Object.entries(HAZARD_LAYERS).map(([key, config]) => (
            <button
              key={key}
              onClick={() => toggleLayer(key as HazardLayerKey)}
              className={`px-3 py-1 text-sm rounded-full border transition-colors ${
                activeLayers.has(key as HazardLayerKey)
                  ? 'bg-blue-600 text-white border-blue-600'
                  : 'bg-white text-gray-700 border-gray-300 hover:bg-gray-50'
              }`}
            >
              {config.name}
            </button>
          ))}
        </div>

        {/* 地図 */}
        <div className="relative h-[350px] bg-gray-100 rounded-lg overflow-hidden">
          {isLoading && (
            <div className="absolute inset-0 flex items-center justify-center z-10">
              <Spinner />
            </div>
          )}
          <div ref={mapContainerRef} className="h-full w-full" />
        </div>

        {/* 凡例 */}
        {getActiveLegend().length > 0 && (
          <div className="bg-gray-50 rounded-lg p-3 space-y-2">
            <p className="text-xs font-medium text-gray-700">凡例</p>
            {getActiveLegend().map((legend) => (
              <div key={legend.name} className="space-y-1">
                <p className="text-xs text-gray-600">{legend.name}</p>
                <div className="flex flex-wrap gap-2">
                  {legend.items.map((item, index) => (
                    <div key={index} className="flex items-center gap-1">
                      <span
                        className="w-4 h-3 rounded-sm border border-gray-300"
                        style={{ backgroundColor: item.color }}
                      />
                      <span className="text-xs text-gray-600">{item.label}</span>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        )}

        {/* データ出典 */}
        <p className="text-xs text-gray-400">
          出典: 国土交通省ハザードマップポータルサイト
        </p>
      </CardContent>
    </Card>
  );
}
