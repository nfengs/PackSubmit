import { defineStore } from 'pinia';

import { getPublicSettings } from '@/api/auth';

const FALLBACK = {
  site_title: 'PackSubmit',
  site_subtitle: 'YFPOQC包装方案提交评审系统',
  brand_mark: 'PS',
  login_captcha: false,
};

const PUBLIC_KEYS = ['site_title', 'site_subtitle', 'brand_mark', 'login_captcha'];

let pending = null;

export const useSiteStore = defineStore('site', {
  state: () => ({
    settings: { ...FALLBACK },
    loaded: false,
  }),
  getters: {
    title: (state) => state.settings.site_title || FALLBACK.site_title,
    subtitle: (state) => state.settings.site_subtitle ?? FALLBACK.site_subtitle,
    brandMark: (state) => state.settings.brand_mark || FALLBACK.brand_mark,
    captchaEnabled: (state) => Boolean(state.settings.login_captcha),
  },
  actions: {
    apply(data) {
      if (!data) return;

      const next = { ...this.settings };
      PUBLIC_KEYS.forEach((key) => {
        if (data[key] !== undefined) next[key] = data[key];
      });
      this.settings = next;
    },
    async load(force = false) {
      if (this.loaded && !force) return;

      if (!pending) {
        pending = getPublicSettings()
          .then((data) => {
            this.apply(data);
            this.loaded = true;
          })
          .catch(() => {
            // 设置接口异常时使用本地默认值，不阻塞页面
            this.loaded = true;
          })
          .finally(() => {
            pending = null;
          });
      }

      await pending;
    },
  },
});
