// WCAG 2.2 AA contrast checker for ProjectOS design tokens
// Normal text >= 4.5:1, Large text / UI components >= 3.0:1

function parseHex(hex) {
  const clean = hex.replace('#', '');
  const n = parseInt(clean, 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function linearize(c) {
  const s = c / 255;
  return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
}

function luminance(hex) {
  const [r, g, b] = parseHex(hex);
  return 0.2126 * linearize(r) + 0.7152 * linearize(g) + 0.0722 * linearize(b);
}

function contrastRatio(fg, bg) {
  const l1 = luminance(fg);
  const l2 = luminance(bg);
  const [hi, lo] = l1 > l2 ? [l1, l2] : [l2, l1];
  return (hi + 0.05) / (lo + 0.05);
}

const pairs = [
  // Light theme
  { label: 'Light: fg-primary on bg-app', fg: '#101828', bg: '#F7F8FA', min: 4.5 },
  { label: 'Light: fg-primary on bg-surface', fg: '#101828', bg: '#FFFFFF', min: 4.5 },
  { label: 'Light: fg-secondary on bg-surface', fg: '#475467', bg: '#FFFFFF', min: 4.5 },
  { label: 'Light: fg-muted on bg-surface', fg: '#5D6678', bg: '#FFFFFF', min: 4.5 },
  { label: 'Light: fg-muted on bg-app', fg: '#5D6678', bg: '#F7F8FA', min: 4.5 },
  { label: 'Light: fg-muted on bg-surface-secondary', fg: '#5D6678', bg: '#F2F4F7', min: 4.5 },
  { label: 'Light: white on primary', fg: '#FFFFFF', bg: '#3157D5', min: 4.5 },
  { label: 'Light: white on primary-hover', fg: '#FFFFFF', bg: '#2445B4', min: 4.5 },
  { label: 'Light: primary-soft-fg on primary-soft', fg: '#1D3FA8', bg: '#EAF0FF', min: 4.5 },
  { label: 'Light: sidebar-fg on sidebar-bg', fg: '#E4E7EC', bg: '#101828', min: 4.5 },
  { label: 'Light: sidebar-fg-muted on sidebar-bg', fg: '#98A2B3', bg: '#101828', min: 4.5 },
  { label: 'Light: white on sidebar-active', fg: '#FFFFFF', bg: '#2445B4', min: 4.5 },
  { label: 'Light: success on white', fg: '#15803D', bg: '#FFFFFF', min: 4.5 },
  { label: 'Light: warning on white', fg: '#B45309', bg: '#FFFFFF', min: 4.5 },
  { label: 'Light: critical on white', fg: '#B42318', bg: '#FFFFFF', min: 4.5 },
  { label: 'Light: info on white', fg: '#175CD3', bg: '#FFFFFF', min: 4.5 },
  // Dark theme
  { label: 'Dark: fg-primary on bg-app', fg: '#F2F4F7', bg: '#0B1220', min: 4.5 },
  { label: 'Dark: fg-primary on bg-surface', fg: '#F2F4F7', bg: '#111B2E', min: 4.5 },
  { label: 'Dark: fg-secondary on bg-surface', fg: '#CDD5DF', bg: '#111B2E', min: 4.5 },
  { label: 'Dark: fg-muted on bg-surface', fg: '#98A2B3', bg: '#111B2E', min: 4.5 },
  { label: 'Dark: fg-muted on bg-surface-secondary', fg: '#98A2B3', bg: '#19263B', min: 4.5 },
  { label: 'Dark: on-primary on primary', fg: '#080F1C', bg: '#769BFF', min: 4.5 },
  { label: 'Dark: sidebar-fg on sidebar-bg', fg: '#CDD5DF', bg: '#080F1C', min: 4.5 },
  { label: 'Dark: sidebar-fg-muted on sidebar-bg', fg: '#98A2B3', bg: '#080F1C', min: 4.5 },
  { label: 'Dark: white on sidebar-active', fg: '#FFFFFF', bg: '#26489C', min: 4.5 },
  { label: 'Dark: success on bg-surface', fg: '#4ADE80', bg: '#111B2E', min: 4.5 },
  { label: 'Dark: warning on bg-surface', fg: '#FBBF24', bg: '#111B2E', min: 4.5 },
  { label: 'Dark: critical on bg-surface', fg: '#FB7185', bg: '#111B2E', min: 4.5 },
  { label: 'Dark: info on bg-surface', fg: '#60A5FA', bg: '#111B2E', min: 4.5 },
];

let failed = 0;
for (const p of pairs) {
  const ratio = contrastRatio(p.fg, p.bg);
  const ok = ratio >= p.min;
  if (!ok) failed++;
  console.log(`${ok ? 'PASS' : 'FAIL'} ${ratio.toFixed(2)}:1 (min ${p.min}:1) — ${p.label} [${p.fg} on ${p.bg}]`);
}

if (failed > 0) {
  console.error(`\n${failed} contrast check(s) failed.`);
  process.exit(1);
}
console.log(`\nAll ${pairs.length} WCAG 2.2 AA contrast checks passed.`);
