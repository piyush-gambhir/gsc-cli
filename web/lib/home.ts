import { FileCheck, Target, TrendingUp } from 'lucide-react';
import { site } from './site';

/** The words on the home page. */
export const home = {
  heading: 'See what brings people to your site',
  intro:
    'Read your Google search traffic and find your next win, yourself or with your coding agent.',
  /** Tabs of the demo, in the order of the sessions in demo.json. */
  examples: [
    { title: 'Next win', icon: Target },
    { title: 'Past week', icon: TrendingUp },
    { title: 'Indexing', icon: FileCheck },
  ],
  /** The social card's description. */
  lede:
    'Your agent can see what people search for to find you, check how Google sees each page, and suggest what to improve.',
  installNote: 'This gets the latest release and puts it on your machine.',
  structuredDescription: site.description,
  keywords: [
    'coding agent',
    'AI agent CLI',
    'agent harness',
    'MCP-free shell integration',
    'terminal automation',
    'Google Search Console automation',
    'Search Console API CLI',
  ],
  agent: {
    service: 'Search Console',
    skillPath: 'gsc/SKILL.md',
    skillCommand: 'npx skills add piyush-gambhir/gsc-cli@gsc',
    loginCommand: 'gsc auth login',
    checkCommand: 'gsc auth status --verify -o json',
    resolveCommand: 'gsc commands resolve -- sites remove https://shop.example.com/',
    envPrefix: 'GSC',
    reads: ['trend', 'sitemaps list'],
    writes: ['sitemaps submit', 'sitemaps delete'],
  },
  cards: {
    title: 'Every card is one command',
    body: 'Pick one to copy the command behind it.',
  },
  coversIntro: 'More rows and more history than the website’s tables show.',
  areas: [
    {
      title: 'Search performance',
      body: 'Totals that match Google’s report, top queries and pages, trends, and comparisons between periods.',
      href: '/docs/commands/performance',
    },
    {
      title: 'Custom queries',
      body: 'Combine any dimension, search type and filter, and get every row Google makes available.',
      href: '/docs/commands/query',
    },
    {
      title: 'Page inspection',
      body: 'See whether Google indexed a page, when it last visited, and which address it treats as the main one.',
      href: '/docs/commands/inspection',
    },
    {
      title: 'Ideas',
      body: 'Find pages that nearly rank, pages people skip, and pages that compete with each other.',
      href: '/docs/commands/insights',
    },
    {
      title: 'Export',
      body: 'Save your data day by day as CSV or NDJSON, and pick up where you left off.',
      href: '/docs/commands/export',
    },
    {
      title: 'Properties and sitemaps',
      body: 'Add or remove properties, and submit or delete sitemaps.',
      href: '/docs/commands/properties',
    },
  ],
  signIn: {
    title: 'Sign in',
    body: 'Your browser opens once for Google sign-in. The token stays in your system keychain.',
    command: 'gsc auth login',
  },
};
