<script lang="ts" setup>
import { computed } from 'vue';

import { VbenIcon } from '@vben/common-ui';
import { loadLocaleMessages } from '@vben/locales';
import {
  preferences,
  updatePreferences,
  usePreferences,
} from '@vben/preferences';

import { $t } from '#/locales';

const { isDark } = usePreferences();
const appName = computed(() => preferences.app.name || 'DevingGo');
const logo = computed(() => preferences.logo.source || '/logo.svg');
const currentLocale = computed(() => preferences.app.locale || 'zh-CN');

function toggleTheme() {
  updatePreferences({
    theme: {
      mode: isDark.value ? 'light' : 'dark',
    },
  });
}

async function toggleLanguage() {
  const next = currentLocale.value === 'zh-CN' ? 'en-US' : 'zh-CN';
  await loadLocaleMessages(next);
  updatePreferences({
    app: {
      locale: next,
    },
  });
}
</script>

<template>
  <div class="relative flex min-h-screen w-full bg-card text-foreground">
    <!-- Top Right Controls -->
    <div class="fixed right-6 top-5 z-20 flex items-center gap-2">
      <button
        type="button"
        :aria-label="
          currentLocale === 'zh-CN' ? 'Switch to English' : '切换为中文'
        "
        class="inline-flex h-8 cursor-pointer items-center rounded bg-muted px-2.5 text-xs font-medium text-muted-foreground transition hover:bg-accent hover:text-primary"
        @click="toggleLanguage"
      >
        {{ currentLocale === 'zh-CN' ? 'EN' : '中文' }}
      </button>
      <button
        type="button"
        :aria-label="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
        class="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded bg-muted text-muted-foreground transition hover:bg-accent hover:text-primary"
        @click="toggleTheme"
      >
        <VbenIcon :icon="isDark ? 'lucide:sun' : 'lucide:moon'" class="h-4 w-4" />
      </button>
    </div>

    <!-- Left Banner Column (Classic Arco Design Pro Dark Slate Panel) -->
    <div
      class="relative hidden w-[460px] shrink-0 flex-col justify-between bg-[#1D2129] p-10 text-white lg:flex dark:border-r dark:border-border dark:bg-[#17171A]"
    >
      <!-- Top Brand Mark -->
      <div class="flex items-center gap-2.5">
        <img :src="logo" :alt="appName" class="h-8 w-8 rounded-md" />
        <span class="text-lg font-medium tracking-tight text-white">
          {{ appName }}
        </span>
      </div>

      <!-- Center Feature Presentation -->
      <div class="my-auto flex flex-col items-center text-center">
        <h2 class="text-xl font-medium tracking-tight text-white">
          {{ $t('page.auth.brandTitle') }}
        </h2>
        <p class="mt-2.5 max-w-xs text-sm leading-relaxed text-[#86909C]">
          {{ $t('page.auth.brandDesc') }}
        </p>

        <!-- Minimal Arco Geometric Architecture Graphic -->
        <svg
          viewBox="0 0 280 150"
          class="mt-10 w-64"
          fill="none"
          aria-hidden="true"
        >
          <rect
            x="24"
            y="18"
            width="232"
            height="114"
            rx="8"
            fill="#272E3B"
            stroke="#3C4658"
            stroke-width="1"
          />
          <rect x="40" y="34" width="56" height="8" rx="4" fill="#165DFF" />
          <rect x="40" y="54" width="108" height="6" rx="3" fill="#4E5969" />
          <rect x="40" y="68" width="84" height="6" rx="3" fill="#3C4658" />
          <rect x="40" y="88" width="54" height="28" rx="4" fill="#1D2129" />
          <rect x="104" y="88" width="54" height="28" rx="4" fill="#1D2129" />
          <rect x="168" y="88" width="72" height="28" rx="4" fill="#165DFF" fill-opacity="0.22" />
          <path
            d="M178 108L192 98L206 103L228 92"
            stroke="#4080FF"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
      </div>

      <!-- Bottom Stack Note -->
      <div class="text-xs text-[#86909C]">
        GoFrame · PostgreSQL · Redis · Asynq
      </div>
    </div>

    <!-- Right Form Area -->
    <div
      class="flex flex-1 flex-col items-center justify-center bg-card px-6 py-12 sm:px-12"
    >
      <!-- Mobile Brand Header -->
      <div class="mb-8 flex items-center gap-2.5 lg:hidden">
        <img :src="logo" :alt="appName" class="h-8 w-8 rounded-md" />
        <span class="text-lg font-medium text-foreground">{{ appName }}</span>
      </div>

      <div class="w-full max-w-[340px]">
        <RouterView />
      </div>

      <footer class="mt-12 text-center text-xs text-muted-foreground">
        Copyright © 2026 {{ appName }}
      </footer>
    </div>
  </div>
</template>
