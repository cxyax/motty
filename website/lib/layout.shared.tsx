/** 文档站导航共享品牌入口及上游项目链接。 */
import type { BaseLayoutProps } from 'fumadocs-ui/layouts/shared';
import { zhCN } from '@fumadocs/language/zh-cn';
import { uiTranslations } from 'fumadocs-ui/i18n';
import { i18n, resolveLang } from '@/lib/i18n';

export const translations = i18n
  .translations()
  .extend(uiTranslations())
  .add({ en: { displayName: 'English' } })
  .preset('zh', zhCN())
  .add({ zh: { displayName: '简体中文' } });

function Logo() {
  return (
    <>
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img src="/logo-light.svg" alt="OpenTerm" className="h-6 w-auto dark:hidden" />
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img src="/logo-dark.svg" alt="OpenTerm" className="hidden h-6 w-auto dark:block" />
    </>
  );
}

export function baseOptions(locale: string): BaseLayoutProps {
  const lang = resolveLang(locale);
  return {
    nav: {
      title: <Logo />,
      url: `/${lang}/docs`,
    },
    links: [
      {
        type: 'main',
        text: lang === 'zh' ? '文档' : 'Documentation',
        url: `/${lang}/docs`,
      },
      {
        type: 'main',
        text: lang === 'zh' ? 'Motty 上游' : 'Motty upstream',
        url: 'https://github.com/t8y2/motty',
      },
    ],
  };
}
