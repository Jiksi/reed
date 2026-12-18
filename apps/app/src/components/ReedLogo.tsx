export function ReedLogo({ className = "size-8" }: { className?: string }) {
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

export function GithubIcon({ className = "h-4 w-4" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.403 5.403 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4" />
      <path d="M9 18c-4.51 2-5-2-7-2" />
    </svg>
  )
}
