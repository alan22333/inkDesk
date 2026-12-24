/**
 * The InkDesk mark: an ink bottle with a cream label and a tiny vermilion nib.
 * It mirrors the app icon (build/appicon.png) and keeps fixed ink-and-paper
 * colours so it reads the same in light and dark UI.
 */
export function BrandMark({ size = 40, className }: { size?: number; className?: string }) {
  return (
    <svg
      viewBox="0 0 64 64"
      width={size}
      height={size}
      className={className}
      role="img"
      aria-label="InkDesk"
    >
      <defs>
        <linearGradient id="inkdesk-tile" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#fdfaf4" />
          <stop offset="1" stopColor="#f1e8d9" />
        </linearGradient>
        <linearGradient id="inkdesk-bottle" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#3f3931" />
          <stop offset="1" stopColor="#211e1a" />
        </linearGradient>
      </defs>
      <rect
        x="1.5"
        y="1.5"
        width="61"
        height="61"
        rx="14"
        fill="url(#inkdesk-tile)"
        stroke="#e4dbcc"
        strokeWidth="1.2"
      />
      <rect x="25.4" y="12.04" width="13.2" height="8.5" rx="2.3" fill="#2d2822" />
      <rect x="27.2" y="13.2" width="9.6" height="1.5" rx="0.75" fill="rgba(255,255,255,0.14)" />
      <rect x="27.16" y="18.9" width="9.68" height="7" fill="#2d2822" />
      <path
        d="M27.16 24.67 C27.16 27.32 22.02 27.17 18.12 30.6 C18.12 38.71 17.49 42.3 17.49 46.98 C17.49 50.57 19.68 51.97 23.42 51.97 L40.58 51.97 C44.32 51.97 46.51 50.57 46.51 46.98 C46.51 42.3 45.88 38.71 45.88 30.6 C42.0 27.17 36.84 27.32 36.84 24.67 Z"
        fill="url(#inkdesk-bottle)"
      />
      <rect x="22.17" y="35.59" width="19.66" height="11.86" rx="2.2" fill="#faf4e8" />
      <path
        d="M32 38.62 C32.59 39.41 33.6 40.38 33.6 41.78 C33.6 43.04 32.95 44.14 32 44.18 C31.05 44.14 30.4 43.04 30.4 41.78 C30.4 40.38 31.41 39.41 32 38.62 Z"
        fill="#b4432f"
      />
      <circle cx="32" cy="42.5" r="0.55" fill="#faf4e8" />
      <rect x="31.89" y="38.95" width="0.22" height="3.3" rx="0.11" fill="#faf4e8" />
    </svg>
  );
}
