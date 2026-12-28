import { Check, Clock } from 'lucide-react';
import { cn } from '@/lib/utils';

const queries = [
  { query: 'waterproof hiking boots', shown: '8,125', position: '4.7' },
  { query: 'how to lace hiking boots', shown: '6,240', position: '6.4' },
  { query: 'merino wool socks', shown: '7,315', position: '8.1', pick: true },
  { query: 'best shoes for snow', shown: '5,480', position: '9.7' },
  { query: 'running belt', shown: '3,960', position: '12.4' },
];

const week = [
  { day: 'Wed', clicks: 211 },
  { day: 'Thu', clicks: 207 },
  { day: 'Fri', clicks: 189 },
  { day: 'Sat', clicks: 152, weekend: true },
  { day: 'Sun', clicks: 161, weekend: true },
  { day: 'Mon', clicks: 215 },
  { day: 'Tue', clicks: 223, best: true },
];

const pages = [
  {
    path: '/boots',
    title: 'On Google',
    state: 'Submitted and indexed',
    crawled: '21 December',
    indexed: true,
  },
  {
    path: '/lacing',
    title: 'Not on Google yet',
    state: 'Crawled, currently not indexed',
    crawled: '20 December',
    indexed: false,
  },
];

/** The searches by rank, the week as a line, and two pages as Google sees them. */
export function Scene({ session }: { session: number }) {
  return [<Ranks key="ranks" />, <Week key="week" />, <Pages key="pages" />][session];
}

function Ranks() {
  return (
    <div className="flex h-full flex-col">
      <p className="mb-2 flex justify-between px-1 text-sm text-soft">
        <span>Average position</span>
        <span>Times shown</span>
      </p>
      <ol className="grid flex-1 gap-1.5">
        {queries.map(({ query, shown, position, pick }) => (
          <li
            key={query}
            className={cn(
              'grid min-h-12 grid-cols-[3rem_minmax(0,1fr)_auto] items-center gap-2 rounded-lg px-3 py-2',
              pick ? 'bg-accent text-on-accent' : 'bg-page',
            )}
          >
            <span className={cn('text-xl font-semibold tabular-nums', !pick && 'text-accent-ink')}>
              {position}
            </span>
            <span className={cn('leading-snug', pick && 'font-semibold')}>{query}</span>
            <span className={cn('text-sm tabular-nums', !pick && 'text-soft')}>{shown}</span>
          </li>
        ))}
      </ol>
    </div>
  );
}

/** Heights run from 130 clicks at the bottom of the plot to 240 at the top. */
const high = (clicks: number) => ((clicks - 130) / 110) * 100;
const middle = (index: number) => ((index + 0.5) / week.length) * 100;
const line = week
  .map(({ clicks }, index) => `${index ? 'L' : 'M'}${middle(index)} ${100 - high(clicks)}`)
  .join('');

function Week() {
  return (
    <div className="flex h-full flex-col">
      <p className="mb-3 flex justify-between px-1 text-sm text-soft">
        <span>Clicks from Google</span>
        <span>16 to 22 December</span>
      </p>
      <div className="relative min-h-56 flex-1">
        <div className="absolute inset-0 grid grid-cols-7">
          {week.map(({ day, weekend }) => (
            <span
              key={day}
              className={cn(
                weekend && 'bg-page',
                day === 'Sat' && 'rounded-l-lg',
                day === 'Sun' && 'rounded-r-lg',
              )}
            />
          ))}
        </div>
        <span className="absolute left-[57.14%] top-3 -translate-x-1/2 text-sm text-soft">Weekend</span>
        <svg
          aria-hidden="true"
          viewBox="0 0 100 100"
          preserveAspectRatio="none"
          className="absolute inset-0 size-full"
        >
          <path d={`${line}V100H${middle(0)}Z`} className="fill-tint" />
          <path
            d={line}
            vectorEffect="non-scaling-stroke"
            strokeWidth="4"
            strokeLinejoin="round"
            strokeLinecap="round"
            className="fill-none stroke-accent"
          />
        </svg>
        {week.map(({ day, clicks, best, weekend }, index) => (
          <div
            key={day}
            className="absolute flex -translate-x-1/2 translate-y-1/2 flex-col items-center"
            style={{ left: `${middle(index)}%`, bottom: `${high(clicks)}%` }}
          >
            <span
              className={cn(
                'absolute bottom-full mb-1.5 text-sm tabular-nums',
                best && 'rounded-md bg-highlight px-1.5 font-semibold text-on-accent',
                weekend && 'bottom-auto top-full mb-0 mt-1.5',
              )}
            >
              {clicks}
            </span>
            <span className={cn('size-3 rounded-full', best ? 'bg-highlight' : 'bg-accent')} />
          </div>
        ))}
      </div>
      <div className="mt-2 grid grid-cols-7 text-center text-sm text-soft">
        {week.map(({ day }) => (
          <span key={day}>{day}</span>
        ))}
      </div>
    </div>
  );
}

function Pages() {
  return (
    <div className="grid h-full gap-2">
      {pages.map(({ path, title, state, crawled, indexed }) => (
        <div
          key={path}
          className={cn(
            'grid grid-cols-[auto_minmax(0,1fr)] content-center gap-x-4 rounded-xl p-4 sm:p-5',
            indexed ? 'bg-accent text-on-accent' : 'bg-page',
          )}
        >
          <span
            className={cn(
              'grid size-12 place-items-center rounded-full',
              indexed ? 'bg-highlight text-on-accent' : 'bg-lift text-soft',
            )}
          >
            {indexed ? (
              <Check className="size-7" strokeWidth={3} />
            ) : (
              <Clock className="size-6" strokeWidth={2.5} />
            )}
          </span>
          <div>
            <h5 className="text-2xl font-semibold leading-tight tracking-[-0.03em]">{title}</h5>
            <p className="mt-0.5 font-medium">{path}</p>
            <p className={cn('mt-3 text-sm leading-relaxed', !indexed && 'text-soft')}>
              {state}
              <br />
              Last crawled {crawled}
            </p>
          </div>
        </div>
      ))}
    </div>
  );
}
