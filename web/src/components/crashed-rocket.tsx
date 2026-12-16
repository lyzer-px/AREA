// SCR-23 illustration: a rocket that missed its page, nose buried in the ground.
export default function CrashedRocket() {
  return (
    <svg className="crashed-rocket" width="260" height="170" viewBox="0 0 260 170" fill="none" aria-hidden="true" focusable="false">
      {/* stars */}
      <g fill="var(--muted)" opacity="0.55">
        <circle cx="30" cy="26" r="2" />
        <circle cx="228" cy="20" r="1.6" />
        <circle cx="240" cy="72" r="2" />
        <circle cx="18" cy="90" r="1.6" />
        <circle cx="74" cy="12" r="1.4" />
      </g>
      {/* smoke from the tail */}
      <g fill="var(--tone-neutral)" stroke="var(--border)" strokeWidth="2">
        <circle cx="86" cy="40" r="15" />
        <circle cx="62" cy="28" r="10" />
        <circle cx="48" cy="46" r="7" />
      </g>
      {/* rocket, upside down and tilted: tail up-left, nose into the ground */}
      <g transform="translate(132 96) rotate(-145)">
        <path d="M0-62c16 13 24 34 24 56v30h-48V-6c0-22 8-43 24-56Z" fill="var(--surface)" stroke="var(--ink)" strokeWidth="3.5" strokeLinejoin="round" />
        <circle cx="0" cy="-20" r="9" fill="var(--tone-info)" stroke="var(--ink)" strokeWidth="3.5" />
        <path d="M-24 6-40 32h16M24 6l16 26H24" fill="var(--accent)" stroke="var(--ink)" strokeWidth="3.5" strokeLinejoin="round" />
        <path d="M-12 24h24l-4 9H-8Z" fill="var(--ink)" />
      </g>
      {/* crater mound over the nose */}
      <path d="M118 142c6-16 18-24 34-24s30 8 36 24Z" fill="var(--tone-neutral)" stroke="var(--border)" strokeWidth="3" strokeLinejoin="round" />
      {/* ground */}
      <path d="M10 142h240" stroke="var(--border)" strokeWidth="3" strokeLinecap="round" />
      {/* dust and a lost bolt */}
      <g stroke="var(--muted)" strokeWidth="2.5" strokeLinecap="round">
        <path d="M110 124l-9-6M118 112l-4-10M196 124l9-6M190 112l5-9" />
      </g>
      <circle cx="214" cy="137" r="4" fill="var(--muted)" />
      <circle cx="58" cy="138" r="3" fill="var(--muted)" />
    </svg>
  );
}
