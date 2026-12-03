export function Mark({ className = 'size-6' }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" fill="none" className={className} aria-hidden="true">
      <rect x="0.75" y="0.75" width="30.5" height="30.5" rx="7" fill="#0B0D12" stroke="#2B3447" strokeWidth="1.5" />
      <path
        d="M5 17.5h5.2l2.6-6.8 3.6 11.4 2.9-8.1 2.2 3.5H27"
        stroke="#22D3EE"
        strokeWidth="2.1"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="25.5" cy="7.5" r="2.2" fill="#10B981" />
    </svg>
  )
}
