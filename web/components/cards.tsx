import {
  ACCENT,
  Command,
  DEEP,
  FOG,
  INK,
  Line,
  NIGHT,
  PANEL,
  R,
  SOFT,
  SUN,
  Sheet,
  T,
  Tick,
} from '@/components/card-kit';

const queries = [
  ['trail running shoes', 612],
  ['waterproof hiking boots', 438],
  ['winter running gloves', 371],
  ['running shoe size chart', 294],
  ['how to lace hiking boots', 217],
] as const;
const shown = 'M0 190 22 180 44 184 66 162 88 168 110 148 132 156 154 132 176 138 200 118';

/** A small shoe shop, seen from Google Search. */
export const cards = [
  <Sheet key="performance">
    <R w={100} h={62} fill={DEEP} />
    <R x={100} w={100} h={62} fill="#6b3fc4" />
    <T y={24} size={9} weight={500} fill="#ffffff">
      Clicks
    </T>
    <T y={48} size={23} weight={600} fill="#ffffff">
      5,840
    </T>
    <T x={114} y={24} size={9} weight={500} fill="#ffffff">
      Impressions
    </T>
    <T x={114} y={48} size={23} weight={600} fill="#ffffff">
      121K
    </T>
    {[92, 126, 160, 194].map((y) => (
      <Line key={y} d={`M0 ${y}H200`} />
    ))}
    <Line d={shown} color="#6b3fc4" width={3} />
    <Line d="M0 172 22 176 44 158 66 164 88 140 110 146 132 118 154 124 176 98 200 104" color={DEEP} width={3} />
    <T y={212} size={8} fill={SOFT}>
      Last 28 days
    </T>
    <Command>gsc trend --last 28d</Command>
  </Sheet>,
  <Sheet key="queries" fill="#e6eeff">
    <T y={30} size={14} weight={600}>
      What people typed
    </T>
    {queries.map(([query, clicks], index) => (
      <g key={query}>
        <R x={10} y={42 + index * 34} w={180} h={29} r={7} fill="#ffffff" />
        <R x={10} y={42 + index * 34} w={(180 * clicks) / 660} h={29} r={7} fill="#b9cffb" />
        <T x={20} y={60 + index * 34} size={9} weight={600}>
          {query}
        </T>
        <T x={182} y={60 + index * 34} size={9} weight={600} end>
          {clicks}
        </T>
      </g>
    ))}
    <Command>gsc top queries</Command>
  </Sheet>,
  <Sheet key="result">
    <R x={12} y={16} w={176} h={30} r={15} fill="#eef0f3" />
    <T x={26} y={34.5} size={10.5} weight={500}>
      waterproof hiking boots
    </T>
    <circle cx="172" cy="30" r="4.5" style={{ fill: 'none', stroke: INK, strokeWidth: 2 }} />
    <Line d="m175.5 33.5 4 4" color={INK} width={2} />
    <circle cx="25" cy="72" r="9" style={{ fill: ACCENT }} />
    <T x={25} y={75.5} size={9} weight={700} middle>
      E
    </T>
    <T x={40} y={70} size={8} weight={500}>
      Example Outdoors
    </T>
    <T x={40} y={80} size={7} fill={SOFT}>
      example.com › boots
    </T>
    <T y={106} size={16} weight={600} fill="#1f4fc0">
      <tspan x={16}>Waterproof boots</tspan>
      <tspan x={16} dy={18}>
        for wet trails
      </tspan>
    </T>
    <T y={144} size={8.6} fill={SOFT}>
      <tspan x={16}>Twelve pairs we walked in for a</tspan>
      <tspan x={16} dy={13}>
        month, and the four that kept
      </tspan>
      <tspan x={16} dy={13}>
        our feet dry.
      </tspan>
    </T>
    <R x={16} y={184} w={60} h={34} r={6} fill="#d8c3a3" />
    <path d="M28 210v-18h12v8q8 4 22 6v4z" style={{ fill: '#6e4a26' }} />
    <R x={82} y={184} w={60} h={34} r={6} fill="#b8cfc1" />
    <path d="M94 210v-18h12v8q8 4 22 6v4z" style={{ fill: '#2e5c43' }} />
    <Command>gsc top pages</Command>
  </Sheet>,
  <Sheet key="position" fill={ACCENT}>
    <T y={32} size={13} weight={600}>
      Average position
    </T>
    <T x={12} y={108} size={80} weight={600}>
      4.7
    </T>
    <T y={127} size={9.5} weight={500}>
      Up from 6.1 a month ago
    </T>
    {[6.1, 5.8, 5.9, 5.3, 5.0, 4.7].map((place, index) => (
      <g key={place}>
        <R
          x={16 + index * 28.4}
          y={226 - (8 - place) * 24}
          w={24}
          h={(8 - place) * 24}
          r={5}
          fill={index === 5 ? '#ffffff' : INK}
        />
      </g>
    ))}
    <Command fill={INK}>gsc insights striking-distance</Command>
  </Sheet>,
  <Sheet key="indexed" fill={NIGHT}>
    <circle cx="48" cy="56" r="30" style={{ fill: '#46c57c' }} />
    <Tick x={48} y={56} s={3.4} color={NIGHT} />
    <T y={116} size={19} weight={600} fill="#ffffff">
      <tspan x={16}>This page is</tspan>
      <tspan x={16} dy={21}>
        on Google
      </tspan>
    </T>
    {['Google can reach it', 'It’s in the sitemap', 'Seen two days ago'].map((text, index) => (
      <g key={text}>
        <R x={12} y={152 + index * 26} w={176} h={22} r={6} fill={PANEL} />
        <Tick x={25} y={163 + index * 26} s={0.8} color="#46c57c" />
        <T x={37} y={166 + index * 26} size={9} fill="#ffffff">
          {text}
        </T>
      </g>
    ))}
    <Command fill={FOG}>gsc inspect example.com/boots</Command>
  </Sheet>,
  <Sheet key="sitemap" fill={SUN}>
    <T y={32} size={14} weight={600}>
      sitemap.xml
    </T>
    <T y={46} size={9} weight={500}>
      248 pages found
    </T>
    <Line d="M100 86V104M40 126V104H160V126M100 104V126M40 152V186M100 152V186M160 152V186" color={INK} width={2} />
    <R x={62} y={60} w={76} h={26} r={7} fill={INK} />
    <T x={100} y={76.5} size={9.5} weight={600} fill="#ffffff" middle>
      example.com
    </T>
    {['boots', 'socks', 'guides'].map((name, index) => (
      <g key={name}>
        <R x={14 + index * 60} y={126} w={52} h={26} r={7} fill="#ffffff" />
        <T x={40 + index * 60} y={142.5} size={9.5} weight={600} middle>
          {name}
        </T>
        <R x={20 + index * 60} y={176} w={40} h={46} r={4} fill="#fff1c4" />
        <R x={26 + index * 60} y={184} w={28} h={12} r={2} fill="#e0aa1a" />
        <R x={26 + index * 60} y={201} w={28} h={3} r={1.5} fill="#e0aa1a" />
        <R x={26 + index * 60} y={208} w={18} h={3} r={1.5} fill="#e0aa1a" />
      </g>
    ))}
    <Command fill={INK}>gsc sitemaps list</Command>
  </Sheet>,
];
