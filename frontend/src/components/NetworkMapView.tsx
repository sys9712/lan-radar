import { useMemo, useState } from 'react';
import { GitBranch, Grid } from 'lucide-react';
import type { Host } from '../types/lan';
import { DEVICE_TYPE_META, getEffectiveDeviceType } from '../lib/deviceTypes';

interface NetworkMapViewProps {
  cidr: string;
  hosts: Host[];
  selectedHostId: string | null;
  onSelectHost: (hostId: string) => void;
}

type MapMode = 'grid' | 'topology';

function extractBasePrefix(cidr: string, hosts: Host[]): string {
  const ipPart = cidr.split('/')[0]?.trim() || '';
  const parts = ipPart.split('.');
  if (parts.length === 4) {
    return `${parts[0]}.${parts[1]}.${parts[2]}`;
  }
  if (hosts.length > 0) {
    const hParts = hosts[0].ip.split('.');
    if (hParts.length === 4) {
      return `${hParts[0]}.${hParts[1]}.${hParts[2]}`;
    }
  }
  return '192.168.1';
}

export function NetworkMapView({
  cidr,
  hosts,
  selectedHostId,
  onSelectHost,
}: NetworkMapViewProps) {
  const [mode, setMode] = useState<MapMode>('grid');
  const prefix = useMemo(() => extractBasePrefix(cidr, hosts), [cidr, hosts]);

  const hostByOctet = useMemo(() => {
    const map = new Map<number, Host>();
    for (const h of hosts) {
      if (!h.ip.startsWith(prefix + '.')) continue;
      const last = Number(h.ip.split('.')[3]);
      if (last >= 1 && last <= 254) {
        const existing = map.get(last);
        if (!existing || (h.online && !existing.online)) {
          map.set(last, h);
        }
      }
    }
    return map;
  }, [hosts, prefix]);

  // Identify center gateway node for Star Topology
  const { centerHost, leafHosts } = useMemo(() => {
    const router =
      hosts.find((h) => getEffectiveDeviceType(h) === 'router' && h.online) ||
      hosts.find((h) => h.ip.endsWith('.1') && h.online) ||
      hosts.find((h) => h.ip.endsWith('.254') && h.online) ||
      null;
    const leaves = hosts.filter((h) => !router || h.id !== router.id);
    return { centerHost: router, leafHosts: leaves };
  }, [hosts]);

  const octets = useMemo(() => Array.from({ length: 254 }, (_, i) => i + 1), []);

  // Radial coordinates for SVG Star Topology
  const svgW = 860;
  const svgH = 540;
  const cx = svgW / 2;
  const cy = svgH / 2;

  return (
    <div className="page-scroll" style={{ padding: '16px 20px' }}>
      <div className="page-header">
        <div>
          <h1 className="page-title">網路地圖與網段視覺化</h1>
          <p className="page-subtitle">
            目前檢視網段 <span className="tabular-mono">{prefix}.1–254</span>（點擊任一裝置節點可開啟右側詳情抽屜）
          </p>
        </div>

        <div className="filter-pills">
          <button
            type="button"
            className={`filter-pill ${mode === 'grid' ? 'active' : ''}`}
            onClick={() => setMode('grid')}
          >
            <Grid size={13} />
            254 格 IP 矩陣
          </button>
          <button
            type="button"
            className={`filter-pill ${mode === 'topology' ? 'active' : ''}`}
            onClick={() => setMode('topology')}
          >
            <GitBranch size={13} />
            星狀拓撲圖
          </button>
        </div>
      </div>

      {/* Legend */}
      <div className="map-legend">
        <span className="legend-item">
          <span className="legend-swatch swatch-online" /> 在線正常
        </span>
        <span className="legend-item">
          <span className="legend-swatch swatch-warn" /> 高延遲 / 掉包
        </span>
        <span className="legend-item">
          <span className="legend-swatch swatch-untrusted" /> 陌生未信任
        </span>
        <span className="legend-item">
          <span className="legend-swatch swatch-offline" /> 已知離線
        </span>
        <span className="legend-item">
          <span className="legend-swatch swatch-empty" /> 未使用 / 空閒
        </span>
      </div>

      {mode === 'grid' ? (
        <div className="ip-grid-container">
          {octets.map((num) => {
            const h = hostByOctet.get(num);
            if (!h) {
              return (
                <div
                  key={num}
                  className="ip-cell cell-empty"
                  title={`${prefix}.${num} — 空閒 / 未回應`}
                >
                  <span className="tabular-mono">.{num}</span>
                </div>
              );
            }
            const effType = getEffectiveDeviceType(h);
            const isSelected = h.id === selectedHostId;
            let stateClass = 'cell-online';
            if (!h.online) {
              stateClass = 'cell-offline';
            } else if (!h.trusted) {
              stateClass = 'cell-untrusted';
            } else if (h.lossPct > 0 || h.rttMs >= 50) {
              stateClass = 'cell-warn';
            }

            const title = `${h.ip} (${DEVICE_TYPE_META[effType].label})\n${h.customName || h.hostname || h.vendor || '未知裝置'}\n狀態：${h.online ? `在線 (${h.rttMs.toFixed(1)} ms)` : '離線'} · ${h.trusted ? '已信任' : '陌生未信任'}\n開放埠：${h.ports.length}`;

            return (
              <button
                key={num}
                type="button"
                className={`ip-cell ${stateClass} ${isSelected ? 'cell-selected' : ''}`}
                onClick={() => onSelectHost(h.id)}
                title={title}
              >
                <span className="tabular-mono" style={{ fontWeight: 600 }}>
                  .{num}
                </span>
                <span className="ip-cell-sub">{DEVICE_TYPE_META[effType].short}</span>
              </button>
            );
          })}
        </div>
      ) : (
        <div className="topology-card">
          {hosts.length === 0 ? (
            <div className="empty-state">
              <GitBranch size={34} style={{ color: 'var(--text-muted)' }} />
              <div>請先執行一次內網掃描以產生星狀網路拓撲圖。</div>
            </div>
          ) : (
            <svg
              viewBox={`0 0 ${svgW} ${svgH}`}
              style={{ width: '100%', height: '100%', maxHeight: '560px', display: 'block' }}
              role="img"
              aria-label="內網星狀拓撲圖"
            >
              {/* Concentric subtle rings */}
              <circle
                cx={cx}
                cy={cy}
                r={145}
                fill="none"
                stroke="var(--border-subtle)"
                strokeDasharray="3 4"
              />
              <circle
                cx={cx}
                cy={cy}
                r={225}
                fill="none"
                stroke="var(--border-subtle)"
                strokeDasharray="3 4"
              />

              {/* Leaf nodes & links */}
              {leafHosts.map((h, idx) => {
                const total = leafHosts.length;
                const useOuter = total > 14 && idx % 2 === 1;
                const radius = total <= 10 ? 175 : useOuter ? 225 : 140;
                const angle = (2 * Math.PI * idx) / Math.max(total, 1) - Math.PI / 2;
                const x = cx + radius * Math.cos(angle);
                const y = cy + radius * Math.sin(angle);
                const isSelected = h.id === selectedHostId;

                const strokeColor = !h.online
                  ? 'var(--border-default)'
                  : !h.trusted
                    ? 'var(--status-warning)'
                    : h.rttMs >= 50 || h.lossPct > 0
                      ? 'var(--status-warning)'
                      : 'var(--status-online)';

                const effType = getEffectiveDeviceType(h);
                const shortLabel = (h.customName || h.hostname || h.ip).slice(0, 14);

                return (
                  <g
                    key={h.id}
                    style={{ cursor: 'pointer' }}
                    onClick={() => onSelectHost(h.id)}
                  >
                    <line
                      x1={cx}
                      y1={cy}
                      x2={x}
                      y2={y}
                      stroke={strokeColor}
                      strokeOpacity={h.online ? 0.55 : 0.25}
                      strokeWidth={isSelected ? 2.2 : 1.2}
                      strokeDasharray={h.online ? undefined : '3 3'}
                    />
                    <circle
                      cx={x}
                      cy={y}
                      r={isSelected ? 20 : 17}
                      fill="var(--bg-elevated)"
                      stroke={isSelected ? 'var(--accent-primary)' : strokeColor}
                      strokeWidth={isSelected ? 2.5 : 1.8}
                    />
                    <text
                      x={x}
                      y={y + 3}
                      textAnchor="middle"
                      fill="var(--text-primary)"
                      fontSize="9.5"
                      fontFamily="var(--font-mono)"
                      fontWeight="600"
                    >
                      .{h.ip.split('.')[3]}
                    </text>
                    <text
                      x={x}
                      y={y + 30}
                      textAnchor="middle"
                      fill="var(--text-secondary)"
                      fontSize="10"
                    >
                      {shortLabel}
                    </text>
                    <title>
                      {`${h.ip} — ${DEVICE_TYPE_META[effType].label} (${h.online ? `${h.rttMs.toFixed(1)} ms` : '離線'})`}
                    </title>
                  </g>
                );
              })}

              {/* Center Gateway / Router node */}
              <g
                style={{ cursor: centerHost ? 'pointer' : 'default' }}
                onClick={() => centerHost && onSelectHost(centerHost.id)}
              >
                <circle
                  cx={cx}
                  cy={cy}
                  r={30}
                  fill="var(--accent-primary-bg)"
                  stroke="var(--accent-primary)"
                  strokeWidth="2.2"
                />
                <text
                  x={cx}
                  y={cy - 2}
                  textAnchor="middle"
                  fill="var(--text-primary)"
                  fontSize="11"
                  fontWeight="700"
                >
                  閘道器
                </text>
                <text
                  x={cx}
                  y={cy + 13}
                  textAnchor="middle"
                  fill="var(--text-secondary)"
                  fontSize="9.5"
                  fontFamily="var(--font-mono)"
                >
                  {centerHost ? centerHost.ip : `${prefix}.1`}
                </text>
              </g>
            </svg>
          )}
        </div>
      )}
    </div>
  );
}
