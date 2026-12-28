// The rocket: AREA's mark. The body takes the accent colour; the window takes the surface, so it reads in both themes.
export default function Logo({ size = 24 }: { size?: number }) {
  return (
    <svg className="logo" width={size} height={size} viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path className="logo-fin" d="M7.5 11 4.5 14.5V17.5l3-2z" />
      <path className="logo-fin" d="M16.5 11l3 3.5v3l-3-2z" />
      <path className="logo-body" d="M12 2.5C15.5 5 16.5 9 16.5 13v2.5h-9V13C7.5 9 8.5 5 12 2.5z" />
      <circle className="logo-window" cx="12" cy="9" r="1.8" />
      <path className="logo-nozzle" d="M10 15.5h4l-.8 1.5h-2.4z" />
      <path className="logo-flame" d="M10.8 17.5 12 21.5l1.2-4z" />
    </svg>
  );
}
