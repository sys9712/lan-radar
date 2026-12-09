import type { LatencySample } from '../types/lan';

interface SparklineProps {
  samples: LatencySample[];
  width?: number;
  height?: number;
  showArea?: boolean;
}

export function Sparkline({
  samples,
  width = 64,
  height = 20,
  showArea = false,
}: SparklineProps) {
  const valid = samples.slice(-20);
  if (valid.length < 2) {
    return (
      <svg width={width} height={height} aria-hidden="true">
        <line
          x1={2}
          y1={height / 2}
          x2={width - 2}
          y2={height / 2}
          stroke="var(--border-default)"
          strokeWidth="1.2"
          strokeDasharray="2 2"
        />
      </svg>
    );
  }

  const values = valid.map((s) => (s.lossPct >= 100 ? 0 : s.rttMs));
  const maxVal = Math.max(...values, 1);
  const padY = 2;
  const usableH = height - padY * 2;
  const stepX = (width - 4) / (values.length - 1);

  const points = values
    .map((v, i) => {
      const x = 2 + i * stepX;
      const y = padY + usableH - (v / maxVal) * usableH;
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(' ');

  const latest = values[values.length - 1];
  const strokeColor =
    latest === 0
      ? 'var(--status-danger)'
      : latest < 10
        ? 'var(--status-online)'
        : latest < 50
          ? 'var(--status-info)'
          : latest < 150
            ? 'var(--status-warning)'
            : 'var(--status-danger)';

  const areaPoints = `2,${height - padY} ${points} ${(width - 2).toFixed(1)},${height - padY}`;

  return (
    <svg width={width} height={height} aria-hidden="true" style={{ display: 'block', flexShrink: 0 }}>
      {showArea && (
        <polygon points={areaPoints} fill={strokeColor} fillOpacity="0.12" />
      )}
      <polyline
        fill="none"
        stroke={strokeColor}
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
        points={points}
      />
    </svg>
  );
}
