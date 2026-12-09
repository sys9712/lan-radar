import { Activity, AlertTriangle, Laptop, ShieldCheck } from 'lucide-react';
import type { DashboardSummary } from '../types/lan';

interface KpiStripProps {
  summary: DashboardSummary;
  onClickAlerts: () => void;
}

export function KpiStrip({ summary, onClickAlerts }: KpiStripProps) {
  const rttClass =
    summary.avgRttMs === 0
      ? ''
      : summary.avgRttMs < 10
        ? 'rtt-good'
        : summary.avgRttMs < 50
          ? 'rtt-normal'
          : summary.avgRttMs < 150
            ? 'rtt-warn'
            : 'rtt-bad';

  return (
    <section className="kpi-strip" aria-label="內網狀態總覽指標">
      <div className="kpi-cell">
        <div className="kpi-label">
          <span>在線主機 / 總已知</span>
          <Laptop size={13} />
        </div>
        <div className="kpi-value-row">
          <span className="kpi-value" style={{ color: 'var(--status-online)' }}>
            {summary.onlineHosts}
          </span>
          <span className="kpi-sub">/ {summary.totalHosts} 台</span>
        </div>
      </div>

      <div className="kpi-cell">
        <div className="kpi-label">
          <span>內網平均延遲</span>
          <Activity size={13} />
        </div>
        <div className="kpi-value-row">
          <span className={`kpi-value ${rttClass}`}>
            {summary.avgRttMs > 0 ? summary.avgRttMs.toFixed(1) : '—'}
          </span>
          <span className="kpi-sub">ms</span>
        </div>
      </div>

      <div className="kpi-cell">
        <div className="kpi-label">
          <span>開放 Port 總數</span>
          <ShieldCheck size={13} />
        </div>
        <div className="kpi-value-row">
          <span className="kpi-value">{summary.totalOpenPorts}</span>
          <span className="kpi-sub">TCP 服務</span>
        </div>
      </div>

      <div
        className="kpi-cell"
        style={{ cursor: 'pointer' }}
        onClick={onClickAlerts}
        title="點擊檢視變動與告警紀錄"
      >
        <div className="kpi-label">
          <span>未讀變動告警</span>
          <AlertTriangle size={13} />
        </div>
        <div className="kpi-value-row">
          <span
            className="kpi-value"
            style={{
              color:
                summary.unreadAlerts > 0
                  ? 'var(--status-danger)'
                  : 'var(--text-primary)',
            }}
          >
            {summary.unreadAlerts}
          </span>
          <span className="kpi-sub">則事件</span>
        </div>
      </div>
    </section>
  );
}
