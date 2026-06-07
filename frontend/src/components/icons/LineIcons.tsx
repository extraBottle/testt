import type {SVGProps} from 'react';

type IconProps = SVGProps<SVGSVGElement>;

function IconBase({children, ...props}: IconProps) {
  return (
    <svg
      aria-hidden="true"
      fill="none"
      height="24"
      stroke="currentColor"
      strokeLinecap="round"
      strokeLinejoin="round"
      strokeWidth="2"
      viewBox="0 0 24 24"
      width="24"
      {...props}
    >
      {children}
    </svg>
  );
}

export function UserIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <path d="M20 21a8 8 0 0 0-16 0" />
      <circle cx="12" cy="7" r="4" />
    </IconBase>
  );
}

export function HomeIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <path d="m3 10 9-7 9 7" />
      <path d="M5 10v10h14V10" />
      <path d="M9 20v-6h6v6" />
    </IconBase>
  );
}

export function SettingsIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <path d="M12 15.5A3.5 3.5 0 1 0 12 8a3.5 3.5 0 0 0 0 7.5Z" />
      <path d="M19.4 15a1.8 1.8 0 0 0 .36 1.98l.04.04a2 2 0 0 1-2.83 2.83l-.04-.04a1.8 1.8 0 0 0-1.98-.36 1.8 1.8 0 0 0-1.1 1.66V21a2 2 0 1 1-4 0v-.09A1.8 1.8 0 0 0 8.75 19.25a1.8 1.8 0 0 0-1.98.36l-.04.04A2 2 0 0 1 3.9 16.82l.04-.04A1.8 1.8 0 0 0 4.3 14.8 1.8 1.8 0 0 0 2.64 13H2.5a2 2 0 1 1 0-4h.14A1.8 1.8 0 0 0 4.3 7.9a1.8 1.8 0 0 0-.36-1.98L3.9 5.88a2 2 0 0 1 2.83-2.83l.04.04a1.8 1.8 0 0 0 1.98.36A1.8 1.8 0 0 0 9.85 1.8V1.7a2 2 0 1 1 4 0v.1a1.8 1.8 0 0 0 1.1 1.66 1.8 1.8 0 0 0 1.98-.36l.04-.04a2 2 0 0 1 2.83 2.83l-.04.04A1.8 1.8 0 0 0 19.4 7.9a1.8 1.8 0 0 0 1.66 1.1h.14a2 2 0 1 1 0 4h-.14A1.8 1.8 0 0 0 19.4 15Z" />
    </IconBase>
  );
}

export function SearchIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <circle cx="11" cy="11" r="7" />
      <path d="m20 20-3.5-3.5" />
    </IconBase>
  );
}

export function GridIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <rect height="7" rx="1.5" width="7" x="3" y="3" />
      <rect height="7" rx="1.5" width="7" x="14" y="3" />
      <rect height="7" rx="1.5" width="7" x="3" y="14" />
      <rect height="7" rx="1.5" width="7" x="14" y="14" />
    </IconBase>
  );
}

export function TvIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <rect height="13" rx="2" width="18" x="3" y="5" />
      <path d="M8 21h8" />
      <path d="M12 18v3" />
    </IconBase>
  );
}

export function PinIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <path d="m15 4 5 5-4 4v4l-2 2-4.5-4.5L5 19l-2-2 4.5-4.5L3 8l2-2h4l4-4Z" />
    </IconBase>
  );
}

export function PinOffIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <path d="m2 2 20 20" />
      <path d="m15 4 5 5-4 4v4" />
      <path d="M9 6H5L3 8l4.5 4.5L3 17l2 2 4.5-4.5L14 19l2-2v-1" />
    </IconBase>
  );
}

export function AppWindowIcon(props: IconProps) {
  return (
    <IconBase {...props}>
      <rect height="16" rx="3" width="16" x="4" y="4" />
      <path d="M8 9h8" />
      <path d="M8 13h4" />
      <path d="M8 17h6" />
    </IconBase>
  );
}
