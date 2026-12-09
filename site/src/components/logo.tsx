export function Logo() {
  return (
    <svg width="32" height="32" viewBox="0 0 120 120" aria-hidden="true">
      <rect width="120" height="120" rx="28" fill="var(--panel)" />
      <path
        d="M60 78 C60 62 36 62 36 46"
        fill="none"
        stroke="var(--muted)"
        strokeWidth="7"
        strokeLinecap="round"
      />
      <path
        d="M60 64 C60 50 84 50 84 34"
        fill="none"
        stroke="var(--accent)"
        strokeWidth="7"
        strokeLinecap="round"
      />
      <circle cx="36" cy="40" r="8" fill="var(--muted)" />
      <circle cx="84" cy="28" r="9" fill="var(--accent)" />
      <path d="M60 104 L60 20" stroke="currentColor" strokeWidth="7" strokeLinecap="round" />
      <circle cx="60" cy="16" r="8" fill="currentColor" />
    </svg>
  );
}
