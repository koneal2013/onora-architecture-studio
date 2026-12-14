import React from 'react';

export interface IconProps extends React.SVGProps<SVGSVGElement> {
  size?: number;
  color?: string;
}

function StrokeIcon({
  size = 18,
  color = 'currentColor',
  children,
  ...rest
}: IconProps & { children: React.ReactNode }): React.ReactElement {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke={color}
      strokeWidth={1.6}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...rest}
    >
      {children}
    </svg>
  );
}

export const IconPlay = (p: IconProps) => (
  <StrokeIcon {...p}>
    <polygon points="7 5 19 12 7 19 7 5" />
  </StrokeIcon>
);

export const IconPause = (p: IconProps) => (
  <StrokeIcon {...p}>
    <rect x="6.5" y="5" width="3.8" height="14" rx="1" />
    <rect x="13.7" y="5" width="3.8" height="14" rx="1" />
  </StrokeIcon>
);

export const IconUndo = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M9 7H4.5v4.5" />
    <path d="M4.5 11.5a7.5 7.5 0 1 1 2.2 5.3" />
  </StrokeIcon>
);

export const IconSun = (p: IconProps) => (
  <StrokeIcon {...p}>
    <circle cx="12" cy="12" r="4.2" />
    <path d="M12 2.5v2M12 19.5v2M21.5 12h-2M4.5 12h-2M18.4 5.6l-1.4 1.4M7 17l-1.4 1.4M18.4 18.4 17 17M7 7 5.6 5.6" />
  </StrokeIcon>
);

export const IconMoon = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M19.8 14.2A7.8 7.8 0 0 1 9.8 4.2a8 8 0 1 0 10 10z" />
  </StrokeIcon>
);

export const IconTools = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4 7h16M4 12h16M4 17h16" />
    <circle cx="9" cy="7" r="2" fill="var(--header-bg, var(--card))" />
    <circle cx="15" cy="12" r="2" fill="var(--header-bg, var(--card))" />
    <circle cx="10" cy="17" r="2" fill="var(--header-bg, var(--card))" />
  </StrokeIcon>
);

export const IconSliders = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4 6h4m4 0h8M4 12h10m4 0h2M4 18h6m4 0h6" />
    <circle cx="10" cy="6" r="2" />
    <circle cx="16" cy="12" r="2" />
    <circle cx="12" cy="18" r="2" />
  </StrokeIcon>
);

export const IconBook = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H12v17H6.5A2.5 2.5 0 0 0 4 22V5.5z" />
    <path d="M20 5.5A2.5 2.5 0 0 0 17.5 3H12v17h5.5a2.5 2.5 0 0 1 2.5 2V5.5z" />
  </StrokeIcon>
);

export const IconCode = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M8.5 8 4 12l4.5 4M15.5 8 20 12l-4.5 4M13.5 5.5l-3 13" />
  </StrokeIcon>
);

export const IconChart = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M3.5 12.5h4l2.2-6 4.1 11.5 2.2-5.5h4.5" />
  </StrokeIcon>
);

export const IconZap = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M13.2 2.8 5.2 13h5.6l-1 8.2 8-10.2h-5.6l1-8.2z" />
  </StrokeIcon>
);

export const IconShield = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M12 3 5 6v5.5c0 4.6 3 8.1 7 9.5 4-1.4 7-4.9 7-9.5V6l-7-3z" />
    <path d="m9.2 12 2 2 3.8-4" />
  </StrokeIcon>
);

export const IconCopy = (p: IconProps) => (
  <StrokeIcon {...p}>
    <rect x="9" y="9" width="11" height="11" rx="2" />
    <path d="M5 15H4.5A1.5 1.5 0 0 1 3 13.5v-9A1.5 1.5 0 0 1 4.5 3h9A1.5 1.5 0 0 1 15 4.5V5" />
  </StrokeIcon>
);

export const IconDownload = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M12 4v11.5M7.5 11.5 12 16l4.5-4.5M4.5 19.5h15" />
  </StrokeIcon>
);

export const IconUpload = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M12 16V4.5M7.5 8.5 12 4l4.5 4.5M4.5 19.5h15" />
  </StrokeIcon>
);

export const IconShare = (p: IconProps) => (
  <StrokeIcon {...p}>
    <circle cx="18" cy="5.5" r="2.5" />
    <circle cx="6" cy="12" r="2.5" />
    <circle cx="18" cy="18.5" r="2.5" />
    <path d="m8.2 10.8 7.6-4.1M8.2 13.2l7.6 4.1" />
  </StrokeIcon>
);

export const IconWrench = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M14.7 6.3a4.5 4.5 0 0 0-5.8 5.8L4 17l3 3 4.9-4.9a4.5 4.5 0 0 0 5.8-5.8l-2.6 2.6-2.4-.6-.6-2.4 2.6-2.6z" />
  </StrokeIcon>
);

export const IconChevronRight = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M9 5.5 15.5 12 9 18.5" />
  </StrokeIcon>
);

export const IconChevronLeft = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M15 5.5 8.5 12 15 18.5" />
  </StrokeIcon>
);

export const IconChevronDown = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M5.5 9 12 15.5 18.5 9" />
  </StrokeIcon>
);

export const IconChevronUp = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M5.5 15 12 8.5 18.5 15" />
  </StrokeIcon>
);

export const IconClose = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M6 6l12 12M18 6 6 18" />
  </StrokeIcon>
);

export const IconCheck = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4.5 12.5 9.3 17.3 19.5 6.8" />
  </StrokeIcon>
);

export const IconPlus = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M12 5v14M5 12h14" />
  </StrokeIcon>
);

export const IconTrash = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4.5 6.5h15M9.5 6.5V4.8c0-.7.6-1.3 1.3-1.3h2.4c.7 0 1.3.6 1.3 1.3v1.7" />
    <path d="M6.5 6.5 7.4 19a1.8 1.8 0 0 0 1.8 1.7h5.6a1.8 1.8 0 0 0 1.8-1.7l.9-12.5" />
    <path d="M10 10.5v6M14 10.5v6" />
  </StrokeIcon>
);

export const IconLink = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M10 14a4 4 0 0 0 5.7 0l2.8-2.8a4 4 0 0 0-5.7-5.7L11.2 7" />
    <path d="M14 10a4 4 0 0 0-5.7 0L5.5 12.8a4 4 0 0 0 5.7 5.7l1.6-1.5" />
  </StrokeIcon>
);

export const IconCursor = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M5.5 4.2 18.8 10.5l-5.7 1.8-2.4 5.7-5.2-13.8z" />
  </StrokeIcon>
);

export const IconRefresh = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M19.5 12a7.5 7.5 0 1 1-2.2-5.3L19.5 9" />
    <path d="M19.5 4.5V9H15" />
  </StrokeIcon>
);

export const IconAlert = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M12 3.5 21.5 20h-19L12 3.5z" />
    <path d="M12 10v4.4M12 17.2v.2" />
  </StrokeIcon>
);

export const IconHelp = (p: IconProps) => (
  <StrokeIcon {...p}>
    <circle cx="12" cy="12" r="8.5" />
    <path d="M9.6 9.5a2.5 2.5 0 0 1 4.8.8c0 1.6-2.4 2-2.4 3.4" />
    <path d="M12 17v.2" />
  </StrokeIcon>
);

export const IconEye = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M2.5 12s3.5-6 9.5-6 9.5 6 9.5 6-3.5 6-9.5 6-9.5-6-9.5-6z" />
    <circle cx="12" cy="12" r="2.8" />
  </StrokeIcon>
);

export const IconEyeOff = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M3 3l18 18" />
    <path d="M10.4 6.2A10.2 10.2 0 0 1 12 6c6 0 9.5 6 9.5 6a16.8 16.8 0 0 1-3.3 4" />
    <path d="M6.4 8.2A16.5 16.5 0 0 0 2.5 12s3.5 6 9.5 6c1.5 0 2.9-.3 4.1-.9" />
  </StrokeIcon>
);

export const IconPanelClose = (p: IconProps) => (
  <StrokeIcon {...p}>
    <rect x="3.5" y="4" width="17" height="16" rx="2" />
    <path d="M9.5 4v16M15.5 9.5 13 12l2.5 2.5" />
  </StrokeIcon>
);

export const IconSoundOn = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4.5 9.5h3.5L13 5.5v13l-5-4H4.5v-5z" />
    <path d="M16.5 9a4.2 4.2 0 0 1 0 6M19 6.8a7.4 7.4 0 0 1 0 10.4" />
  </StrokeIcon>
);

export const IconSoundOff = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4.5 9.5h3.5L13 5.5v13l-5-4H4.5v-5z" />
    <path d="m16.5 9.5 4 5m0-5-4 5" />
  </StrokeIcon>
);

export const IconPrinter = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M7 8V4h10v4" />
    <rect x="4" y="8" width="16" height="8" rx="2" />
    <path d="M7 13h10v7H7v-7z" />
  </StrokeIcon>
);

export const IconCompass = (p: IconProps) => (
  <StrokeIcon {...p}>
    <circle cx="12" cy="12" r="8.5" />
    <polygon points="15.5 8.5 13.5 13.5 8.5 15.5 10.5 10.5 15.5 8.5" />
  </StrokeIcon>
);

export const IconBookmark = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M6.5 4h11a1 1 0 0 1 1 1v15.5L12 16.2l-6.5 4.3V5a1 1 0 0 1 1-1z" />
  </StrokeIcon>
);

export const IconArrowRight = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M4.5 12h15M13.5 6.5 19.5 12l-6 5.5" />
  </StrokeIcon>
);

export const IconTrendingUp = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M3.5 17 9.5 11l4 4 7-7" />
    <path d="M15.5 8H20.5V13" />
  </StrokeIcon>
);

export const IconInfo = (p: IconProps) => (
  <StrokeIcon {...p}>
    <circle cx="12" cy="12" r="8.5" />
    <path d="M12 11v5M12 8v.2" />
  </StrokeIcon>
);

export const IconExternalLink = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M14.5 4.5h5v5M19.5 4.5l-8.5 8.5" />
    <path d="M17.5 13.5v5a1.5 1.5 0 0 1-1.5 1.5h-10A1.5 1.5 0 0 1 4.5 18.5v-10A1.5 1.5 0 0 1 6 7h5" />
  </StrokeIcon>
);

export const IconUpgrade = (p: IconProps) => (
  <StrokeIcon {...p}>
    <path d="M12 19V5M6.5 10.5 12 5l5.5 5.5" />
    <path d="M6 19.5h12" />
  </StrokeIcon>
);
