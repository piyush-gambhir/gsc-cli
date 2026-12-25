import { site } from './site';

/** The words on the home page. */
export const home = {
  lede:
    'See what people search for to find you, how Google sees each page, and keep a copy of the data.',
  platforms: 'For macOS and Linux.',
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
  steps: [
    {
      title: 'Sign in',
      body: 'Your browser opens once for Google sign-in. The token stays in your system keychain.',
      command: 'gsc auth login',
    },
    {
      title: 'Try it',
      body: 'Compare your traffic with the previous period.',
      command: 'gsc performance --compare previous',
    },
  ],
};
