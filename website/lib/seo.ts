/** 为文档站生成品牌、语言和页面元数据，站点域名由部署环境提供。 */
import type { Metadata } from 'next';
import { i18n } from '@/lib/i18n';

/**
 * Everything that describes the site to a crawler lives here: the canonical
 * host, the copy that goes into titles and descriptions, and the JSON-LD the
 * pages embed. Pages only decide *which* path they are; this file decides how
 * that path is described, so a locale or host rename is a one-line change.
 *
 * 部署时通过 NEXT_PUBLIC_SITE_URL 指定公开域名，本地预览使用 localhost。
 */
export type Locale = 'en' | 'zh';

export const locales = i18n.languages as readonly Locale[];

export const site = {
  url: process.env.NEXT_PUBLIC_SITE_URL || 'http://localhost:3000',
  name: 'OpenTerm',
  github: 'https://github.com/t8y2/motty',
  releases: 'https://github.com/t8y2/motty/releases',
  /** The R2 mirror of the release packages, see tools/mirror-release.sh. */
  download: 'https://dl.motty.page',
} as const;

/** hreflang values. Chinese pages are Simplified Chinese, hence zh-CN. */
export const hreflang: Record<Locale, string> = { en: 'en', zh: 'zh-CN' };

export const copy: Record<Locale, { title: string; description: string; keywords: string[] }> = {
  en: {
    title: 'OpenTerm — SSH, SFTP and remote desktop documentation',
    description:
      'Native desktop SSH workspace: terminal, SFTP/SCP, port forwarding, VNC and RDP desktops, and an AI assistant in one window. Go, no Electron. Free for macOS, Windows and Linux.',
    keywords: [
      'SSH client',
      'SFTP client',
      'SCP',
      'port forwarding',
      'jump host',
      'VNC client',
      'RDP client',
      'SSH terminal',
      'MCP server',
      'AI assistant',
      'macOS',
      'Windows',
      'Linux',
    ],
  },
  zh: {
    title: 'OpenTerm — SSH、SFTP 与远程桌面文档',
    description:
      '原生桌面 SSH 工作台：终端、SFTP/SCP、端口转发、VNC 与 RDP 远程桌面、AI 助手都在一个窗口里。Go 编写，没有 Electron，空闲时保持安静。免费开源，支持 macOS、Windows 和 Linux。',
    keywords: [
      'SSH 客户端',
      'SFTP 客户端',
      'SCP',
      '端口转发',
      '跳板机',
      'VNC 客户端',
      'RDP 客户端',
      'SSH 终端',
      'MCP 服务器',
      'AI 助手',
      'macOS',
      'Windows',
      'Linux',
    ],
  },
};

export function absolute(path: string): string {
  return new URL(path, site.url).toString();
}

/** `/zh` for the home page, `/en/docs/terminal` for a doc page. */
export function localePath(lang: Locale, path = ''): string {
  return `/${lang}${path === '/' ? '' : path}`;
}

/**
 * Canonical plus hreflang. `path` is the locale-independent part (`''` for the
 * home page, `/docs/x` for a doc page). Only pass locales whose page exists:
 * a hreflang pointing at a 404 is worse than no hreflang.
 */
export function alternates(
  lang: Locale,
  path = '',
  available: readonly Locale[] = locales,
): NonNullable<Metadata['alternates']> {
  const languages: Record<string, string> = {};
  for (const l of available) languages[hreflang[l]] = absolute(localePath(l, path));
  languages['x-default'] = absolute(localePath('zh', path));
  return { canonical: absolute(localePath(lang, path)), languages };
}


/** 社交图片的说明包含一次品牌名称。 */
function ogAlt(title: string): string {
  return title.startsWith(site.name) ? title : `${site.name} — ${title}`;
}

export function openGraph(
  lang: Locale,
  path: string,
  title: string,
  description: string,
  type: 'website' | 'article' = 'website',
): NonNullable<Metadata['openGraph']> {
  const shared = {
    url: absolute(localePath(lang, path)),
    siteName: site.name,
    locale: lang === 'zh' ? 'zh_CN' : 'en_US',
    alternateLocale: [lang === 'zh' ? 'en_US' : 'zh_CN'],
    title,
    description,
    images: [
      {
        url: '/icon-512.png',
        width: 512,
        height: 512,
        alt: ogAlt(title),
      },
    ],
  };

  return type === 'article' ? { ...shared, type: 'article' } : { ...shared, type: 'website' };
}

export function twitter(title: string, description: string): NonNullable<Metadata['twitter']> {
  return {
    card: 'summary_large_image',
    title,
    description,
    images: [{ url: '/icon-512.png', width: 512, height: 512, alt: ogAlt(title) }],
  };
}

/** Shared crawler policy: index everything but the search API. */
export const robots: NonNullable<Metadata['robots']> = {
  index: true,
  follow: true,
  googleBot: {
    index: true,
    follow: true,
    'max-image-preview': 'large',
    'max-snippet': -1,
    'max-video-preview': -1,
  },
};

export function organizationJsonLd(): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'Organization',
    '@id': `${site.url}/#organization`,
    name: site.name,
    url: site.url,
    logo: { '@type': 'ImageObject', url: absolute('/icon-512.png'), width: 512, height: 512 },
    description: copy.en.description,
  };
}

export function websiteJsonLd(lang: Locale): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'WebSite',
    '@id': `${site.url}/#website`,
    name: site.name,
    url: site.url,
    description: copy[lang].description,
    inLanguage: hreflang[lang],
    publisher: { '@id': `${site.url}/#organization` },
  };
}

export function softwareApplicationJsonLd(lang: Locale): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    '@id': `${site.url}/#software`,
    name: site.name,
    url: absolute(localePath(lang)),
    description: copy[lang].description,
    applicationCategory: 'DeveloperApplication',
    applicationSubCategory: 'SSH client',
    operatingSystem: 'macOS, Windows, Linux',
    installUrl: absolute(localePath(lang, '/docs/guides/install')),
    softwareHelp: absolute(localePath(lang, '/docs')),
    license: 'https://www.apache.org/licenses/LICENSE-2.0',
    isAccessibleForFree: true,
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
    inLanguage: hreflang[lang],
  };
}

export function breadcrumbJsonLd(
  lang: Locale,
  trail: readonly { name: string; path: string }[],
): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'BreadcrumbList',
    itemListElement: trail.map((crumb, index) => ({
      '@type': 'ListItem',
      position: index + 1,
      name: crumb.name,
      item: absolute(localePath(lang, crumb.path)),
    })),
  };
}

export function techArticleJsonLd(
  lang: Locale,
  path: string,
  title: string,
  description: string,
  dates: { published: string; modified: string },
  translation?: { lang: Locale; path: string },
): Record<string, unknown> {
  const url = absolute(localePath(lang, path));
  return {
    '@context': 'https://schema.org',
    '@type': 'TechArticle',
    '@id': `${url}#article`,
    headline: title,
    description,
    url,
    mainEntityOfPage: url,
    image: absolute('/icon-512.png'),
    datePublished: dates.published,
    dateModified: dates.modified,
    inLanguage: hreflang[lang],
    isPartOf: { '@id': `${site.url}/#website` },
    about: { '@id': `${site.url}/#software` },
    publisher: { '@id': `${site.url}/#organization` },
    ...(translation
      ? { workTranslation: absolute(localePath(translation.lang, translation.path)) }
      : {}),
  };
}

/** FAQPage for the home page; the same questions and answers are visible there. */
export function faqJsonLd(items: { q: string; a: string }[]): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'FAQPage',
    mainEntity: items.map((item) => ({
      '@type': 'Question',
      name: item.q,
      acceptedAnswer: { '@type': 'Answer', text: item.a },
    })),
  };
}

/**
 * 生成页面引用的文档站和应用信息。
 */
export function siteGraph(lang: Locale): Record<string, unknown>[] {
  return [organizationJsonLd(), websiteJsonLd(lang), softwareApplicationJsonLd(lang)];
}

/**
 * A page that is not the app itself: it belongs to the site, and points at the
 * app by `@id` instead of repeating its description.
 */
export function webPageJsonLd(
  lang: Locale,
  path: string,
  title: string,
  description: string,
  extra: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'WebPage',
    url: absolute(localePath(lang, path)),
    name: title,
    description,
    inLanguage: hreflang[lang],
    isPartOf: { '@id': `${site.url}/#website` },
    mainEntity: { '@id': `${site.url}/#software` },
    ...extra,
  };
}

/** The download page lists the packages as its significant links. */
export function downloadPageJsonLd(
  lang: Locale,
  title: string,
  description: string,
  files: string[],
): Record<string, unknown> {
  return webPageJsonLd(lang, '/download', title, description, { significantLink: files });
}
