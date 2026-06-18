/** Флакон духов — плейсхолдер для карточек без фото */
export function BottleIcon({ size = 48 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 48 48"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
    >
      {/* Горлышко */}
      <rect x="20" y="4" width="8" height="4" rx="2" fill="#c4a09a" />
      {/* Колпачок */}
      <rect x="18" y="8" width="12" height="5" rx="2" fill="#b08880" />
      {/* Тело флакона */}
      <rect x="10" y="13" width="28" height="30" rx="8" fill="#e8dbd7" />
      {/* Блик */}
      <rect x="14" y="17" width="5" height="18" rx="2.5" fill="rgba(255,255,255,0.55)" />
      {/* Этикетка */}
      <rect x="13" y="27" width="22" height="10" rx="3" fill="rgba(107,39,55,0.12)" />
    </svg>
  )
}

/** Пустая корзина */
export function BagIcon({ size = 48 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 48 48"
      fill="none"
      stroke="#c4a09a"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path d="M14 10h20l3 26H11L14 10z" />
      <path d="M18 10V8a6 6 0 0112 0v2" />
    </svg>
  )
}

/** Пустое избранное */
export function HeartOutlineIcon({ size = 56 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 56 56"
      fill="none"
      stroke="#c4a09a"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path d="M28 46s-20-12.5-20-24a12 12 0 0120-9.17A12 12 0 0148 22c0 11.5-20 24-20 24z" />
    </svg>
  )
}

/** Замок — требуется авторизация */
export function LockIcon({ size = 56 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 56 56"
      fill="none"
      stroke="#c4a09a"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      xmlns="http://www.w3.org/2000/svg"
    >
      <rect x="12" y="26" width="32" height="22" rx="5" />
      <path d="M18 26v-8a10 10 0 0120 0v8" />
      <circle cx="28" cy="37" r="3" fill="#c4a09a" stroke="none" />
    </svg>
  )
}

/** Лупа — ничего не найдено */
export function SearchEmptyIcon({ size = 56 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 56 56"
      fill="none"
      stroke="#c4a09a"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      xmlns="http://www.w3.org/2000/svg"
    >
      <circle cx="24" cy="24" r="14" />
      <path d="M34 34l10 10" />
      <path d="M19 24h10M24 19v10" strokeWidth="1.5" />
    </svg>
  )
}

/** Листок — каталог недоступен */
export function LeafIcon({ size = 56 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 56 56"
      fill="none"
      stroke="#c4a09a"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path d="M14 42C14 42 14 20 36 14C36 14 42 36 20 44" />
      <path d="M14 42l12-12" />
    </svg>
  )
}

/** Логотип-цветок для страницы входа */
export function FlowerLogoIcon({ size = 56 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 56 56"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
    >
      {/* Лепестки */}
      <ellipse cx="28" cy="14" rx="6" ry="10" fill="#c4a09a" opacity="0.7" />
      <ellipse cx="28" cy="14" rx="6" ry="10" fill="#c4a09a" opacity="0.7" transform="rotate(60 28 28)" />
      <ellipse cx="28" cy="14" rx="6" ry="10" fill="#c4a09a" opacity="0.7" transform="rotate(120 28 28)" />
      <ellipse cx="28" cy="14" rx="6" ry="10" fill="#c4a09a" opacity="0.7" transform="rotate(180 28 28)" />
      <ellipse cx="28" cy="14" rx="6" ry="10" fill="#c4a09a" opacity="0.7" transform="rotate(240 28 28)" />
      <ellipse cx="28" cy="14" rx="6" ry="10" fill="#c4a09a" opacity="0.7" transform="rotate(300 28 28)" />
      {/* Центр */}
      <circle cx="28" cy="28" r="8" fill="#6b2737" />
    </svg>
  )
}
