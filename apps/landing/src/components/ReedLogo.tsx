export function ReedLogo({ className = "h-8 w-8" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 512 512"
      role="img"
      aria-label="reed logo"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
    >
      <rect width="512" height="512" rx="116" fill="#103D33" />
      <path d="M166 144V404" stroke="#8CF5BE" strokeWidth="18" strokeLinecap="round" />
      <rect x="138" y="184" width="56" height="116" rx="28" fill="#8CF5BE" />
      <path d="M256 72V404" stroke="#8CF5BE" strokeWidth="18" strokeLinecap="round" />
      <rect x="228" y="112" width="56" height="132" rx="28" fill="#8CF5BE" />
      <path d="M346 176V404" stroke="#8CF5BE" strokeWidth="18" strokeLinecap="round" />
      <rect x="318" y="216" width="56" height="104" rx="28" fill="#8CF5BE" />
    </svg>
  )
}
