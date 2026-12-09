import { useState } from 'react';
import { Bell, CheckCheck, Trash2 } from 'lucide-react';
import type { AlertEvent, AlertType } from '../types/lan';

interface AlertsViewProps {
  alerts: AlertEvent[];
  onMarkRead: (alertId: string) => void;
  onMarkAllRead: () => void;
  onClearAll: () => void;
  onInspectHost: (hostId: string) => void;
}

const TYPE_LABELS: Record<AlertType, string> = {
  NEW_DEVICE: '新裝置接入',
  IP_CHANGED: 'IP 變更',
  HOST_OFFLINE: '主機離線',
  HOST_ONLINE: '主機上線',
  PORT_OPENED: 'Port 新增',
  PORT_CLOSED: 'Port 關閉',
};

export function AlertsView({
  alerts,
  onMarkRead,
  onMarkAllRead,
  onClearAll,
  onInspectHost,
}: AlertsViewProps) {
  const [filterType, setFilterType] = useState<'ALL' | AlertType>('ALL');

  const filtered =
    filterType === 'ALL' ? alerts : alerts.filter((a) => a.type === filterType);

  return (
    <div className="page-scroll">
      <div className="page-header">
        <div>
          <h1 className="page-title">變動與告警紀錄</h1>
          <p className="page-subtitle">
            追蹤內網新裝置加入、DHCP IP 異動、主機上下線與開放 Port 變更時間軸
          </p>
        </div>

        <div style={{ display: 'flex', gap: '8px' }}>
          <button
            type="button"
            className="btn btn-sm"
            onClick={onMarkAllRead}
            disabled={alerts.every((a) => a.read)}
          >
            <CheckCheck size={13} />
            全部標記已讀
          </button>
          <button
            type="button"
            className="btn btn-danger btn-sm"
            onClick={onClearAll}
            disabled={alerts.length === 0}
          >
            <Trash2 size={13} />
            清除紀錄
          </button>
        </div>
      </div>

      <div className="filter-pills" style={{ flexWrap: 'wrap' }}>
        <button
          type="button"
          className={`filter-pill ${filterType === 'ALL' ? 'active' : ''}`}
          onClick={() => setFilterType('ALL')}
        >
          全部 ({alerts.length})
        </button>
        {(Object.keys(TYPE_LABELS) as AlertType[]).map((t) => {
          const count = alerts.filter((a) => a.type === t).length;
          return (
            <button
              key={t}
              type="button"
              className={`filter-pill ${filterType === t ? 'active' : ''}`}
              onClick={() => setFilterType(t)}
            >
              {TYPE_LABELS[t]} ({count})
            </button>
          );
        })}
      </div>

      {filtered.length === 0 ? (
        <div className="empty-state">
          <Bell size={34} style={{ color: 'var(--text-muted)' }} />
          <div style={{ fontSize: '14px', fontWeight: 600, color: 'var(--text-primary)' }}>
            目前沒有變動告警紀錄
          </div>
          <div style={{ fontSize: '12.5px' }}>
            當多次掃描或定時掃描偵測到新裝置、主機離線、IP 或 Port 變動時，事件會自動記錄在此。
          </div>
        </div>
      ) : (
        <div className="alert-list">
          {filtered.map((a) => (
            <div
              key={a.id}
              className={`alert-item type-${a.type}`}
              style={{ opacity: a.read ? 0.72 : 1 }}
            >
              <div style={{ minWidth: 0 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                  {!a.read && <span className="unread-dot" />}
                  <span style={{ fontWeight: 600, fontSize: '13px' }}>{a.title}</span>
                  <span className="port-pill">{TYPE_LABELS[a.type]}</span>
                </div>
                <div style={{ marginTop: '4px', color: 'var(--text-primary)' }}>{a.message}</div>
                {a.details && (
                  <div
                    className="tabular-mono"
                    style={{ marginTop: '4px', fontSize: '11.5px', color: 'var(--text-muted)' }}
                  >
                    {a.details}
                  </div>
                )}
              </div>

              <div
                style={{
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'flex-end',
                  gap: '6px',
                  flexShrink: 0,
                }}
              >
                <span className="tabular-mono" style={{ fontSize: '11.5px', color: 'var(--text-muted)' }}>
                  {new Date(a.timestamp).toLocaleString()}
                </span>
                <div style={{ display: 'flex', gap: '6px' }}>
                  {!a.read && (
                    <button
                      type="button"
                      className="btn btn-sm"
                      onClick={() => onMarkRead(a.id)}
                    >
                      已讀
                    </button>
                  )}
                  <button
                    type="button"
                    className="btn btn-sm"
                    onClick={() => onInspectHost(a.hostId)}
                  >
                    查看主機
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
