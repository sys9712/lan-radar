import type { RefObject } from 'react';
import { Radar, Search } from 'lucide-react';
import type { Host } from '../types/lan';
import { Sparkline } from './Sparkline';

export type DeviceFilter = 'all' | 'online' | 'offline' | 'ports';

interface DeviceTableProps {
  hosts: Host[];
  selectedHostId: string | null;
  searchQuery: string;
  filter: DeviceFilter;
  scanning: boolean;
  searchInputRef: RefObject<HTMLInputElement | null>;
  onSearchChange: (q: string) => void;
  onFilterChange: (f: DeviceFilter) => void;
  onSelectHost: (hostId: string) => void;
  onStartScan: () => void;
}

function getRttClass(rttMs: number, lossPct: number): string {
  if (lossPct > 0 || rttMs >= 150) return 'rtt-bad';
  if (rttMs >= 50) return 'rtt-warn';
  if (rttMs < 10) return 'rtt-good';
  return 'rtt-normal';
}

function formatRelativeTime(ts: number): string {
  if (!ts) return '—';
  const diffSec = Math.max(0, Math.floor((Date.now() - ts) / 1000));
  if (diffSec < 60) return '剛剛';
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)} 分鐘前`;
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)} 小時前`;
  return new Date(ts).toLocaleDateString();
}

export function DeviceTable({
  hosts,
  selectedHostId,
  searchQuery,
  filter,
  scanning,
  searchInputRef,
  onSearchChange,
  onFilterChange,
  onSelectHost,
  onStartScan,
}: DeviceTableProps) {
  const counts = {
    all: hosts.length,
    online: hosts.filter((h) => h.online).length,
    offline: hosts.filter((h) => !h.online).length,
    ports: hosts.filter((h) => h.online && h.ports.length > 0).length,
  };

  const q = searchQuery.trim().toLowerCase();
  const filtered = hosts.filter((h) => {
    if (filter === 'online' && !h.online) return false;
    if (filter === 'offline' && h.online) return false;
    if (filter === 'ports' && (!h.online || h.ports.length === 0)) return false;
    if (!q) return true;
    const portStr = h.ports.map((p) => `${p.port} ${p.service}`).join(' ').toLowerCase();
    return (
      h.ip.toLowerCase().includes(q) ||
      h.mac.toLowerCase().includes(q) ||
      h.hostname.toLowerCase().includes(q) ||
      h.customName.toLowerCase().includes(q) ||
      h.vendor.toLowerCase().includes(q) ||
      h.note.toLowerCase().includes(q) ||
      portStr.includes(q)
    );
  });

  return (
    <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
      <div className="filter-bar">
        <div className="search-box">
          <Search size={14} className="search-box-icon" />
          <input
            ref={searchInputRef}
            type="text"
            className="search-input"
            value={searchQuery}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder="搜尋 IP、主機名、MAC、廠商、Port..."
            aria-label="搜尋裝置"
          />
          <span className="search-kbd">⌘K</span>
        </div>

        <div className="filter-pills">
          {(
            [
              ['all', '全部', counts.all],
              ['online', '在線', counts.online],
              ['offline', '離線', counts.offline],
              ['ports', '有開放 Port', counts.ports],
            ] as const
          ).map(([key, label, count]) => (
            <button
              key={key}
              type="button"
              className={`filter-pill ${filter === key ? 'active' : ''}`}
              onClick={() => onFilterChange(key)}
            >
              <span>{label}</span>
              <span className="tabular-mono" style={{ opacity: 0.75 }}>
                {count}
              </span>
            </button>
          ))}
        </div>
      </div>

      {hosts.length === 0 ? (
        <div className="empty-state">
          <Radar size={36} style={{ color: 'var(--text-muted)' }} />
          <div style={{ fontSize: '15px', fontWeight: 600, color: 'var(--text-primary)' }}>
            尚未掃描任何內網裝置
          </div>
          <div style={{ maxWidth: '360px', fontSize: '12.5px' }}>
            確認上方目標網段（CIDR）後，點擊「立即掃描」即可探索區域網路內的所有電腦 IP、MAC、延遲與開放 Port。
          </div>
          <button
            type="button"
            className="btn btn-primary"
            onClick={onStartScan}
            disabled={scanning}
            style={{ marginTop: '6px' }}
          >
            立即開始首次掃描
          </button>
        </div>
      ) : filtered.length === 0 ? (
        <div className="empty-state">
          <div style={{ fontSize: '14px', fontWeight: 600, color: 'var(--text-primary)' }}>
            沒有符合篩選條件的裝置
          </div>
          <div style={{ fontSize: '12.5px' }}>請調整關鍵字或切換狀態篩選條件。</div>
        </div>
      ) : (
        <div className="table-scroll">
          <table className="data-table">
            <thead>
              <tr>
                <th style={{ width: '78px' }}>狀態</th>
                <th style={{ width: '132px' }}>IP 位址</th>
                <th style={{ width: '175px' }}>主機名稱 / 備註</th>
                <th style={{ width: '190px' }}>MAC 與網卡廠商</th>
                <th style={{ width: '148px' }} className="align-right">
                  延遲 / 趨勢
                </th>
                <th>開放 Port 與服務</th>
                <th style={{ width: '88px' }} className="align-right">
                  最後在線
                </th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((h) => {
                const isSelected = h.id === selectedHostId;
                const displayName = h.customName || h.hostname || '—';
                const visiblePorts = h.ports.slice(0, 4);
                const extraCount = h.ports.length - visiblePorts.length;

                return (
                  <tr
                    key={h.id}
                    className={`${isSelected ? 'selected' : ''} ${!h.online ? 'offline-row' : ''}`}
                    onClick={() => onSelectHost(h.id)}
                  >
                    <td>
                      <span className="status-cell">
                        <span className={`status-dot ${h.online ? 'online' : 'offline'}`} />
                        <span>{h.online ? '在線' : '離線'}</span>
                      </span>
                    </td>
                    <td className="tabular-mono" style={{ fontWeight: 500 }}>
                      {h.ip}
                    </td>
                    <td>
                      <div style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                        <span style={{ fontWeight: h.customName ? 600 : 400 }}>{displayName}</span>
                        {h.customName && h.hostname && h.customName !== h.hostname && (
                          <span
                            style={{
                              marginLeft: '6px',
                              fontSize: '11px',
                              color: 'var(--text-muted)',
                            }}
                          >
                            ({h.hostname})
                          </span>
                        )}
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', flexDirection: 'column', lineHeight: 1.2 }}>
                        <span className="tabular-mono" style={{ fontSize: '11.5px' }}>
                          {h.mac || '—'}
                        </span>
                        <span
                          style={{
                            fontSize: '11px',
                            color: 'var(--text-muted)',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                          }}
                        >
                          {h.vendor || '未知廠商'}
                        </span>
                      </div>
                    </td>
                    <td className="align-right">
                      {h.online ? (
                        <div className="rtt-cell">
                          <span className={`tabular-mono ${getRttClass(h.rttMs, h.lossPct)}`}>
                            {h.rttMs.toFixed(1)} ms
                          </span>
                          <Sparkline samples={h.latencyHistory} width={56} height={18} />
                        </div>
                      ) : (
                        <span className="tabular-mono" style={{ color: 'var(--text-muted)' }}>
                          —
                        </span>
                      )}
                    </td>
                    <td>
                      <div className="port-list-inline">
                        {visiblePorts.length === 0 ? (
                          <span style={{ color: 'var(--text-muted)', fontSize: '12px' }}>無開放埠</span>
                        ) : (
                          <>
                            {visiblePorts.map((p) => (
                              <span
                                key={p.port}
                                className={`port-pill ${p.risk === 'sensitive' ? 'sensitive' : ''}`}
                                title={p.banner ? `${p.port}/${p.service} — ${p.banner}` : `${p.port}/${p.service}`}
                              >
                                {p.risk === 'sensitive' && <span className="port-pill-dot" />}
                                <span>{p.port}</span>
                                <span className="port-pill-svc">{p.service}</span>
                              </span>
                            ))}
                            {extraCount > 0 && (
                              <span className="port-pill port-pill-more">+{extraCount}</span>
                            )}
                          </>
                        )}
                      </div>
                    </td>
                    <td
                      className="align-right tabular-mono"
                      style={{ fontSize: '11.5px', color: 'var(--text-muted)' }}
                    >
                      {formatRelativeTime(h.lastSeen)}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
