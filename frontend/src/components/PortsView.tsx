import { useMemo, useState } from 'react';
import { Network, Search } from 'lucide-react';
import type { Host, PortInfo } from '../types/lan';

interface PortsViewProps {
  hosts: Host[];
  onInspectHost: (hostId: string) => void;
}

interface PortGroup {
  port: number;
  service: string;
  risk: 'normal' | 'sensitive';
  entries: Array<{ host: Host; info: PortInfo }>;
}

export function PortsView({ hosts, onInspectHost }: PortsViewProps) {
  const [query, setQuery] = useState('');
  const [sensitiveOnly, setSensitiveOnly] = useState(false);

  const groups = useMemo<PortGroup[]>(() => {
    const map = new Map<number, PortGroup>();
    for (const h of hosts) {
      if (!h.online) continue;
      for (const p of h.ports) {
        let g = map.get(p.port);
        if (!g) {
          g = { port: p.port, service: p.service, risk: p.risk, entries: [] };
          map.set(p.port, g);
        }
        g.entries.push({ host: h, info: p });
      }
    }
    return Array.from(map.values()).sort((a, b) => a.port - b.port);
  }, [hosts]);

  const q = query.trim().toLowerCase();
  const filtered = groups.filter((g) => {
    if (sensitiveOnly && g.risk !== 'sensitive') return false;
    if (!q) return true;
    return (
      String(g.port).includes(q) ||
      g.service.toLowerCase().includes(q) ||
      g.entries.some(
        (e) =>
          e.host.ip.includes(q) ||
          e.host.hostname.toLowerCase().includes(q) ||
          e.host.customName.toLowerCase().includes(q) ||
          e.info.banner.toLowerCase().includes(q)
      )
    );
  });

  return (
    <div className="page-scroll">
      <div className="page-header">
        <div>
          <h1 className="page-title">Port 與服務總覽</h1>
          <p className="page-subtitle">
            依開放埠號反查內網各主機提供的服務（點擊主機可跳轉檢視詳情）
          </p>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <div className="search-box" style={{ width: '230px' }}>
            <Search size={14} className="search-box-icon" />
            <input
              type="text"
              className="search-input"
              style={{ paddingRight: '10px' }}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="篩選 Port、服務或 IP..."
            />
          </div>
          <button
            type="button"
            className={`filter-pill ${sensitiveOnly ? 'active' : ''}`}
            onClick={() => setSensitiveOnly((v) => !v)}
          >
            僅顯示敏感埠
          </button>
        </div>
      </div>

      {filtered.length === 0 ? (
        <div className="empty-state">
          <Network size={34} style={{ color: 'var(--text-muted)' }} />
          <div style={{ fontSize: '14px', fontWeight: 600, color: 'var(--text-primary)' }}>
            目前沒有開放的 Port 紀錄
          </div>
          <div style={{ fontSize: '12.5px' }}>
            執行內網掃描後，所有偵測到的 SSH、HTTP、SMB、RDP、資料庫等服務將會自動歸類於此。
          </div>
        </div>
      ) : (
        <div className="ports-grid">
          {filtered.map((g) => (
            <div key={g.port} className="port-group-card">
              <div className="port-group-head">
                <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                  <span className={`port-pill ${g.risk === 'sensitive' ? 'sensitive' : ''}`}>
                    {g.risk === 'sensitive' && <span className="port-pill-dot" />}
                    {g.port}
                  </span>
                  <span style={{ fontWeight: 600, fontSize: '13.5px' }}>{g.service}</span>
                </div>
                <span className="tabular-mono" style={{ fontSize: '12px', color: 'var(--text-muted)' }}>
                  {g.entries.length} 台主機
                </span>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: '5px' }}>
                {g.entries.map(({ host, info }) => (
                  <button
                    key={`${g.port}-${host.id}`}
                    type="button"
                    className="port-host-item"
                    onClick={() => onInspectHost(host.id)}
                  >
                    <div style={{ minWidth: 0 }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                        <span className="tabular-mono" style={{ fontWeight: 500 }}>
                          {host.ip}
                        </span>
                        <span
                          style={{
                            fontSize: '12px',
                            color: 'var(--text-secondary)',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                          }}
                        >
                          {host.customName || host.hostname || host.vendor || ''}
                        </span>
                      </div>
                      {info.banner && (
                        <div
                          className="tabular-mono"
                          style={{
                            fontSize: '11px',
                            color: 'var(--text-muted)',
                            marginTop: '2px',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                          }}
                        >
                          {info.banner}
                        </div>
                      )}
                    </div>
                  </button>
                ))}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
