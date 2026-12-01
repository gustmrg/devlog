import type { SVGProps } from "react";

export function DevLogIcon(props: SVGProps<SVGSVGElement>) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2.1}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...props}
    >
      <line x1="9" y1="3" x2="15" y2="3" />
      <circle cx="12" cy="13.5" r="7.5" />
      <path d="M8.5 11.5L11 13.5L8.5 15.5" />
      <line x1="12.75" y1="15.5" x2="15.5" y2="15.5" />
    </svg>
  );
}
