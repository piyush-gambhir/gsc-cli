import { Badge, Box, Canvas, Draw, Move, type SceneProps, Text, Traveller, View } from '@/components/scene-kit';

const queries = [
  { query: 'waterproof hiking boots', position: 4.7 },
  { query: 'how to lace hiking boots', position: 6.4 },
  { query: 'merino wool socks', position: 8.1 },
  { query: 'best shoes for snow', position: 9.7 },
  { query: 'running belt', position: 12.4 },
];
const clicks = [211, 207, 189, 152, 161, 215, 223];
const names = ['Wed', 'Thu', 'Fri', 'Sat', 'Sun', 'Mon', 'Tue'];
const at = (index: number) => [36 + index * 68, 268 - (clicks[index] - 140) * 2.3];
const trend = clicks.map((_, index) => `${index ? 'L' : 'M'}${at(index).join(' ')}`).join('');
const road = 'M132 180C200 90 280 90 348 180';

/** The search worth improving lifts out, a week draws itself, a sitemap makes the trip. */
export function Scene({ session, step, done }: SceneProps) {
  return (
    <Canvas>
      <View on={session === 0}>
        {queries.map(({ query, position }, index) => {
          const on = session === 0 && step >= 1;
          const pick = index === 2 && session === 0 && done;
          return (
            <Move key={query} x={pick ? 14 : 34} y={(on ? 14 : 40) + index * 68} show={on} delay={done ? 0 : index * 120}>
              <Box w={pick ? 452 : 412} h={56} fill={pick ? 'accent' : 'raised'} />
              <text x="22" y="34" fontSize="15" fontWeight={pick ? 600 : 450} fill={pick ? '#17191c' : 'var(--ink)'}>
                {query}
              </text>
              <Move x={pick ? 430 : 392}>
                <text y="34" fontSize="15" textAnchor="end" fontWeight="600" fill={pick ? '#17191c' : 'var(--soft)'}>
                  {`position ${position}`}
                </text>
              </Move>
            </Move>
          );
        })}
      </View>

      <View on={session === 1}>
        <Text x={20} y={34} size={18} bold>
          Clicks from Google
        </Text>
        <Move show={session === 1 && step >= 1} delay={700}>
          <Box x={206} y={60} w={136} h={230} r={10} />
          <Text x={274} y={84} anchor="middle" color="soft">
            Weekend
          </Text>
        </Move>
        <Draw d={trend} on={session === 1 && step >= 1} time={1300} width={3.5} />
        {clicks.map((value, index) => {
          const [x, y] = at(index);
          const best = index === 6 && done;
          return (
            <Move key={index} show={session === 1 && step >= 1} delay={200 + index * 160}>
              <circle cx={x} cy={y} r="5.5" fill="var(--page)" stroke="var(--brand)" strokeWidth="3" />
              <Text x={x} y={index === 3 || index === 4 ? y + 28 : y - 16} anchor="middle" bold={best || index === 3} color={best || index === 3 ? 'ink' : 'soft'}>
                {value}
              </Text>
            </Move>
          );
        })}
        {names.map((name, index) => (
          <Text key={name} x={36 + index * 68} y={322} anchor="middle" color="soft">
            {name}
          </Text>
        ))}
      </View>

      <View on={session === 2}>
        <Draw d={road} on={session === 2} color="line" width={3} />
        <Traveller path={road} on={session === 2 && step >= 2} r={8} time={1800} />
        <Traveller path={road} on={session === 2 && step >= 2} r={8} time={1800} delay={600} />
        <g transform="translate(24 180)">
          <Box w={190} h={104} r={14} />
          <Text x={20} y={38} size={16} bold>
            sitemap.xml
          </Text>
          <Text x={20} y={64} color="soft">
            example.com
          </Text>
          <Move show={session === 2 && step >= 1}>
            <Text x={20} y={86} size={13} color="brand" bold>
              {step >= 2 ? 'Sent' : 'Checked, not sent yet'}
            </Text>
          </Move>
        </g>
        <g transform="translate(266 180)">
          <Box w={190} h={104} r={14} stroke={session === 2 && step >= 2 ? 'accent' : undefined} />
          <Text x={20} y={38} size={16} bold>
            Search Console
          </Text>
          <Text x={20} y={64} color="soft">
            {session === 2 && step >= 2 ? 'Has the sitemap' : 'Waiting'}
          </Text>
          <Move x={166} y={24} scale={session === 2 && step >= 2 ? 1 : 0} show={session === 2 && step >= 2} delay={700}>
            <Badge kind="good" />
          </Move>
        </g>
      </View>
    </Canvas>
  );
}
