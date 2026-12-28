import {
  ACCENT,
  type CardData,
  CORAL,
  DEEP,
  DEEPER,
  FOG,
  HIGHLIGHT,
  INK,
  Line,
  R,
  SOFT,
  T,
  Tick,
} from '@/components/card-kit';

const typed = [
  ['trail running shoes', '612'],
  ['waterproof hiking boots', '438'],
  ['winter running gloves', '371'],
  ['running shoe size chart', '294'],
] as const;

/** Clicks for each day of the week, as heights. */
const week = [211, 207, 189, 152, 161, 215, 223].map(
  (clicks, index) => [18 + index * 27, 200 - (clicks - 150) * 0.72] as const,
);

/** A small shoe shop on Google. Each card shows only what its command prints, with the facts of demo.json. */
export const cards: CardData[] = [
  {
    command: 'gsc top queries --limit 4',
    fill: '#ffffff',
    face: (
      <>
        <T y={38} size={20} weight={650}>
          What people typed
        </T>
        {typed.map(([query, clicks], index) => (
          <g key={query}>
            <R x={12} y={56 + index * 37} w={176} h={31} r={15.5} fill="#e9edf6" />
            <circle
              cx="27"
              cy={70.5 + index * 37}
              r="4"
              style={{ fill: 'none', stroke: INK, strokeWidth: 1.8 }}
            />
            <Line d={`m30.2 ${73.7 + index * 37} 3 3`} width={1.8} />
            <T x={37} y={75 + index * 37} size={10} weight={550}>
              {query}
            </T>
            <T x={178} y={75.5 + index * 37} size={11.5} weight={650} end>
              {clicks}
            </T>
          </g>
        ))}
        <T x={178} y={211} size={10.5} fill={SOFT} end>
          Clicks
        </T>
      </>
    ),
  },
  {
    command: 'gsc trend --last 7d',
    fill: HIGHLIGHT,
    face: (
      <>
        <T y={34} size={13} weight={600}>
          Tuesday, 22 December
        </T>
        <T x={11} y={106} size={86} weight={650}>
          223
        </T>
        <T y={128} size={13} weight={600}>
          clicks from Google
        </T>
        <Line d={`M${week.map((point) => point.join(' ')).join('L')}`} width={5} />
        {week.map(([x, y], index) => (
          <circle
            key={x}
            cx={x}
            cy={y}
            r={index === 6 ? 9 : 4.5}
            style={{ fill: index === 6 ? '#ffffff' : INK, stroke: INK, strokeWidth: 4 }}
          />
        ))}
      </>
    ),
  },
  {
    command: 'gsc insights striking-distance',
    fill: CORAL,
    face: (
      <>
        <T y={38} size={20} weight={650}>
          merino wool socks
        </T>
        <T y={56} size={12} weight={500}>
          Shown 7,315 times, 142 clicks
        </T>
        <g transform="translate(123 70)">
          <path
            d="M14 0H62V74Q62 88 51 96L22 119Q8 130-5 119T-6 93L14 74Z"
            style={{ fill: '#ffffff' }}
          />
          <path d="M14 0H62V18H14Z" style={{ fill: INK }} />
          <path d="M14 28H62V38H14ZM14 48H62V58H14Z" style={{ fill: ACCENT }} />
          <path d="M-6 93 22 119Q8 130-5 119T-6 93Z" style={{ fill: INK }} />
          <path d="M62 66V74Q62 88 51 96 40 84 46 72T62 66Z" style={{ fill: INK }} />
        </g>
        <T x={12} y={186} size={64} weight={650}>
          8.1
        </T>
        <T y={206} size={12} weight={600}>
          Average position
        </T>
      </>
    ),
  },
  {
    command: 'gsc inspect https://example.com/boots',
    fill: ACCENT,
    face: (
      <>
        <R x={12} y={16} w={176} h={102} r={10} fill="#ffffff" />
        <path
          d="M34 34H64V66Q66 76 82 78 98 80 98 92V98H34Z"
          style={{ fill: INK }}
        />
        <R x={34} y={98} w={64} h={7} r={2} fill={CORAL} />
        <Line d="M66 52H74M66 61H76" color={INK} width={3} />
        <circle cx="148" cy="66" r="27" style={{ fill: HIGHLIGHT }} />
        <Tick x={148} y={66} s={3} color={INK} />
        <T y={148} size={24} weight={650}>
          Submitted
        </T>
        <T y={172} size={24} weight={650}>
          and indexed
        </T>
        <T y={194} size={12} weight={500}>
          Last crawled 21 December
        </T>
      </>
    ),
  },
  {
    command: 'gsc sitemaps list',
    fill: DEEP,
    dark: true,
    face: (
      <>
        <T y={38} size={22} weight={650} fill="#ffffff">
          sitemap.xml
        </T>
        <path d="M12 62 56 52V142L12 152Z" style={{ fill: HIGHLIGHT }} />
        <path d="M56 52 100 62V152L56 142Z" style={{ fill: '#ffffff' }} />
        <path d="M100 62 144 52V142L100 152Z" style={{ fill: HIGHLIGHT }} />
        <path d="M144 52 188 62V152L144 142Z" style={{ fill: '#ffffff' }} />
        <Line d="M28 130Q46 92 72 108T116 118 146 100" color={INK} width={4} dash="1 9" />
        <path
          d="M158 112Q140 92 140 80A18 18 0 0 1 176 80Q176 92 158 112Z"
          style={{ fill: CORAL }}
        />
        <circle cx="158" cy="80" r="6.5" style={{ fill: INK }} />
        <circle cx="28" cy="130" r="6" style={{ fill: INK }} />
        <R x={12} y={164} w={84} h={42} r={8} fill={DEEPER} />
        <T x={22} y={182} size={14} weight={650} fill="#ffffff">
          0
        </T>
        <T x={22} y={197} size={11} fill={FOG}>
          errors
        </T>
        <R x={104} y={164} w={84} h={42} r={8} fill={DEEPER} />
        <T x={114} y={182} size={14} weight={650} fill="#ffffff">
          2
        </T>
        <T x={114} y={197} size={11} fill={FOG}>
          warnings
        </T>
      </>
    ),
  },
];
