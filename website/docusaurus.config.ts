import type {Config} from '@docusaurus/types';
import type * as Preset from '@docusaurus/preset-classic';

const config: Config = {
  title: 'Seriema',
  url: 'https://seriemahq.github.io',
  baseUrl: '/seriema/',
  organizationName: 'seriemahq',
  projectName: 'seriema',
  onBrokenLinks: 'throw',
  future: {v4: true},
  // To add a language, list it here and add its folder under i18n/.
  i18n: {defaultLocale: 'en', locales: ['en', 'pt-BR', 'es']},
  presets: [
    ['classic', {
      docs: {routeBasePath: '/', sidebarPath: './sidebars.ts'},
      blog: false,
      theme: {customCss: './src/css/custom.css'},
    } satisfies Preset.Options],
  ],
  themeConfig: {
    colorMode: {respectPrefersColorScheme: true},
    navbar: {title: 'Seriema', items: [{type: 'localeDropdown', position: 'right'}]},
  } satisfies Preset.ThemeConfig,
};

export default config;
