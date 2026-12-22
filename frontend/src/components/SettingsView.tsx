import { useEffect, useState } from 'react';
import { Download, Power, Save, Send } from 'lucide-react';
import type { ScanConfig } from '../types/lan';

interface SettingsViewProps {
  config: ScanConfig;
  onSaveConfig: (cfg: ScanConfig) => Promise<void>;
  onTestWebhook: (url: string) => Promise<void>;
  onExport: (format: 'csv' | 'json') => Promise<void>;
  onQuitApp: () => Promise<void>;
}

export function SettingsView({
  config,
  onSaveConfig,
  onTestWebhook,
  onExport,
  onQuitApp,
}: SettingsViewProps) {
  const [draft, setDraft] = useState<ScanConfig>(config);
  const [saving, setSaving] = useState(false);
  const [testingWebhook, setTestingWebhook] = useState(false);

  useEffect(() => {
    setDraft(config);
  }, [config]);

  const handleSave = async () => {
    setSaving(true);
    try {
      await onSaveConfig(draft);
    } finally {
      setSaving(false);
    }
  };

  const handleTestWebhook = async () => {
    setTestingWebhook(true);
    try {
      await onTestWebhook(draft.webhookUrl);
    } finally {
      setTestingWebhook(false);
    }
  };

  return (
    <div className="page-scroll">
      <div className="page-header">
        <div>
          <h1 className="page-title">掃描設定與報表匯出</h1>
          <p className="page-subtitle">
            調整並發效能、自訂 Port 清單、告警降噪規則、Webhook 推播，或匯出資產報表
          </p>
        </div>

        <button
          type="button"
          className="btn btn-primary"
          onClick={handleSave}
          disabled={saving}
        >
          <Save size={14} />
          {saving ? '儲存中...' : '儲存設定'}
        </button>
      </div>

      <div className="settings-grid">
        <section className="settings-panel">
          <div style={{ fontWeight: 600, fontSize: '14px' }}>日常體驗與視窗行為</div>

          <label className="toggle-row">
            <span>開啟程式時自動掃描內網一次</span>
            <input
              type="checkbox"
              checked={draft.scanOnStartup}
              onChange={(e) => setDraft({ ...draft, scanOnStartup: e.target.checked })}
            />
          </label>

          <label className="toggle-row">
            <span>關閉視窗時最小化並繼續背景監控（不結束程式）</span>
            <input
              type="checkbox"
              checked={draft.closeToBackground}
              onChange={(e) => setDraft({ ...draft, closeToBackground: e.target.checked })}
            />
          </label>

          <label className="toggle-row">
            <span>隨作業系統開機自動啟動</span>
            <input
              type="checkbox"
              checked={draft.launchAtLogin}
              onChange={(e) => setDraft({ ...draft, launchAtLogin: e.target.checked })}
            />
          </label>

          <p style={{ margin: 0, fontSize: '12px', color: 'var(--text-secondary)', lineHeight: 1.5 }}>
            提示：開啟背景監控後，關閉視窗會最小化至工作列 / Dock 並維持定時掃描（完整系統列圖示待升級 Wails v3）。若需完全關閉，請使用下方按鈕。
          </p>
          <div>
            <button
              type="button"
              className="btn btn-sm btn-danger"
              onClick={() => void onQuitApp()}
            >
              <Power size={13} />
              完全結束程式
            </button>
          </div>
        </section>

        <section className="settings-panel">
          <div style={{ fontWeight: 600, fontSize: '14px' }}>掃描引擎參數</div>

          <div className="field-row">
            <label className="field-label" htmlFor="cfg-custom-ports">
              自訂 Port 清單（支援逗號與區間，例如 22,80,443,8000-8090）
            </label>
            <input
              id="cfg-custom-ports"
              type="text"
              className="control-input tabular-mono"
              value={draft.customPorts}
              onChange={(e) => setDraft({ ...draft, customPorts: e.target.value })}
            />
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px' }}>
            <div className="field-row">
              <label className="field-label" htmlFor="cfg-concurrency">
                掃描並發數 (1–128)
              </label>
              <input
                id="cfg-concurrency"
                type="number"
                min={1}
                max={128}
                className="control-input tabular-mono"
                value={draft.concurrency}
                onChange={(e) =>
                  setDraft({ ...draft, concurrency: Number(e.target.value) || 64 })
                }
              />
            </div>

            <div className="field-row">
              <label className="field-label" htmlFor="cfg-timeout">
                單次探測逾時 (ms)
              </label>
              <input
                id="cfg-timeout"
                type="number"
                min={200}
                max={5000}
                step={100}
                className="control-input tabular-mono"
                value={draft.timeoutMs}
                onChange={(e) =>
                  setDraft({ ...draft, timeoutMs: Number(e.target.value) || 800 })
                }
              />
            </div>
          </div>
        </section>

        <section className="settings-panel">
          <div style={{ fontWeight: 600, fontSize: '14px' }}>變動偵測與降噪通知規則</div>

          <label className="toggle-row">
            <span>啟用作業系統原生桌面通知</span>
            <input
              type="checkbox"
              checked={draft.enableOsNotify}
              onChange={(e) => setDraft({ ...draft, enableOsNotify: e.target.checked })}
            />
          </label>

          <label className="toggle-row">
            <span>偵測到新裝置接入時告警 (NEW_DEVICE)</span>
            <input
              type="checkbox"
              checked={draft.notifyNewDevice}
              onChange={(e) => setDraft({ ...draft, notifyNewDevice: e.target.checked })}
            />
          </label>

          <label className="toggle-row">
            <span>主機離線或重新上線時告警 (HOST_OFFLINE / ONLINE)</span>
            <input
              type="checkbox"
              checked={draft.notifyOffline}
              onChange={(e) => setDraft({ ...draft, notifyOffline: e.target.checked })}
            />
          </label>

          <label className="toggle-row" style={{ paddingLeft: '14px', color: 'var(--text-secondary)' }}>
            <span>↳ 僅針對「已釘選的重要主機」發送上下線告警（降低日常筆電休眠噪音）</span>
            <input
              type="checkbox"
              disabled={!draft.notifyOffline}
              checked={draft.offlinePinnedOnly}
              onChange={(e) => setDraft({ ...draft, offlinePinnedOnly: e.target.checked })}
            />
          </label>

          <label className="toggle-row">
            <span>裝置開放或關閉 Port 時告警 (PORT_OPENED / CLOSED)</span>
            <input
              type="checkbox"
              checked={draft.notifyPortChange}
              onChange={(e) => setDraft({ ...draft, notifyPortChange: e.target.checked })}
            />
          </label>

          <label className="toggle-row">
            <span>已知 MAC 裝置的 DHCP IP 變更時告警 (IP_CHANGED)</span>
            <input
              type="checkbox"
              checked={draft.notifyIpChange}
              onChange={(e) => setDraft({ ...draft, notifyIpChange: e.target.checked })}
            />
          </label>
        </section>

        <section className="settings-panel">
          <div style={{ fontWeight: 600, fontSize: '14px' }}>外部 Webhook 告警推播</div>
          <p style={{ margin: 0, fontSize: '12.5px', color: 'var(--text-secondary)' }}>
            自動相容 Discord Webhook、Slack Incoming Webhook 或自訂 JSON API 端點，內網異常時即時推播到手機或群組。
          </p>
          <div className="field-row">
            <label className="field-label" htmlFor="cfg-webhook-url">
              Webhook URL（留空代表停用）
            </label>
            <input
              id="cfg-webhook-url"
              type="url"
              className="control-input tabular-mono"
              value={draft.webhookUrl}
              onChange={(e) => setDraft({ ...draft, webhookUrl: e.target.value })}
              placeholder="https://discord.com/api/webhooks/..."
            />
          </div>
          <div>
            <button
              type="button"
              className="btn btn-sm"
              onClick={handleTestWebhook}
              disabled={!draft.webhookUrl.trim() || testingWebhook}
            >
              <Send size={13} />
              {testingWebhook ? '發送中...' : '發送測試通知'}
            </button>
          </div>
        </section>

        <section className="settings-panel">
          <div style={{ fontWeight: 600, fontSize: '14px' }}>匯出內網狀態報表</div>
          <p style={{ margin: 0, fontSize: '12.5px', color: 'var(--text-secondary)' }}>
            將目前已知的內網主機清單（含 IP、種類、信任狀態、MAC、網卡廠商、延遲、開放 Port 與自訂備註）匯出留存。
          </p>
          <div style={{ display: 'flex', gap: '10px', marginTop: '4px' }}>
            <button type="button" className="btn" onClick={() => onExport('csv')}>
              <Download size={14} />
              匯出 CSV 試算表
            </button>
            <button type="button" className="btn" onClick={() => onExport('json')}>
              <Download size={14} />
              匯出 JSON 完整資料
            </button>
          </div>
        </section>
      </div>
    </div>
  );
}
