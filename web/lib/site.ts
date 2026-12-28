export const site = {
  name: 'gsc-cli',
  binary: 'gsc',
  logo: 'gsc',
  repo: 'piyush-gambhir/gsc-cli',
  tagline: 'Give your agent Search Console',
  description:
    'gsc-cli is an independent, unofficial open-source CLI for Google Search Console. Sign in with your Google account to read search performance, see how Google indexed your pages, manage sitemaps and properties, and export your data, from a scriptable tool built for coding agents first.',
  accent: 'oklch(0.72 0.13 265)',
  accentHex: '#7ca2f6',
  /** The one bright colour that plays against the accent. It must carry dark text. */
  highlight: 'oklch(0.86 0.165 82)',
  installCommand:
    'curl -fsSL https://raw.githubusercontent.com/piyush-gambhir/gsc-cli/main/install.sh | sh',
  /** Page, link preview and post descriptions for the home page. */
  metadata: {
    description:
      'Independent, unofficial Google Search Console CLI for coding agents: search performance, URL Inspection, sitemaps, properties, bulk export, and insights, with JSON output and safe automation.',
    openGraph:
      'Agent-ready Google Search Console CLI: search performance, URL Inspection, sitemaps, and bulk export, with JSON output, read-only safety, and dry runs.',
    twitter:
      'Agent-ready Google Search Console CLI: search performance, URL Inspection, sitemaps, and bulk export, with JSON output, read-only safety, and dry runs.',
  },
  /** The first paragraph of llms.txt. */
  llmsIntro:
    'gsc-cli (binary: gsc) is an independent, unofficial command-line interface for Google Search Console, built for coding agents first. It covers all 10 active Search Console API methods: Search Analytics with every option, URL Inspection, sitemaps, and properties, plus period comparisons, resumable bulk export, and locally computed insights. Agents should run commands with -o json --no-input, use --read-only unless asked to change something, and preview writes with --dry-run. Run gsc freshness before trusting the last few days, take totals from gsc performance instead of summing query or page rows, and treat gsc inspect as Google\'s indexed view, not a live test.',
};
