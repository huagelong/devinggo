<script lang="ts" setup>
import { onMounted, reactive, ref } from 'vue';

import { $t } from '@vben/locales';

import { useAuthStore } from '#/store';

import { Button, Checkbox, Input } from 'tdesign-vue-next';

defineOptions({ name: 'Login' });

const authStore = useAuthStore();

const REMEMBER_ME_KEY = `REMEMBER_ME_USERNAME_${window.location.hostname}`;

const form = reactive({
  username: '',
  password: '',
});

const errors = reactive({
  username: '',
  password: '',
});

const rememberMe = ref(false);

onMounted(() => {
  const saved = localStorage.getItem(REMEMBER_ME_KEY);
  if (saved) {
    form.username = saved;
    rememberMe.value = true;
  }
});

function validate() {
  errors.username = form.username.trim() ? '' : $t('authentication.usernameTip');
  errors.password = form.password ? '' : $t('authentication.passwordTip');
  return !errors.username && !errors.password;
}

async function handleSubmit() {
  if (!validate() || authStore.loginLoading) {
    return;
  }
  localStorage.setItem(
    REMEMBER_ME_KEY,
    rememberMe.value ? form.username.trim() : '',
  );
  await authStore.authLogin({
    username: form.username.trim(),
    password: form.password,
  });
}
</script>

<template>
  <form class="flex flex-col" novalidate @submit.prevent="handleSubmit">
    <div class="mb-7">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">
        {{ $t('page.auth.loginTitle') }}
      </h1>
      <p class="mt-1.5 text-sm text-muted-foreground">
        {{ $t('page.auth.loginSubtitle') }}
      </p>
    </div>

    <div class="flex flex-col gap-4">
      <div class="flex flex-col gap-1.5">
        <label for="login-username" class="text-sm font-medium text-foreground">
          {{ $t('authentication.username') }}
        </label>
        <Input
          id="login-username"
          v-model="form.username"
          :placeholder="$t('authentication.usernameTip')"
          :status="errors.username ? 'error' : 'default'"
          autocomplete="username"
          size="large"
          clearable
          @change="errors.username = ''"
          @enter="handleSubmit"
        />
        <span v-if="errors.username" class="text-xs text-destructive">
          {{ errors.username }}
        </span>
      </div>

      <div class="flex flex-col gap-1.5">
        <label for="login-password" class="text-sm font-medium text-foreground">
          {{ $t('authentication.password') }}
        </label>
        <Input
          id="login-password"
          v-model="form.password"
          type="password"
          :placeholder="$t('authentication.password')"
          :status="errors.password ? 'error' : 'default'"
          autocomplete="current-password"
          size="large"
          @change="errors.password = ''"
          @enter="handleSubmit"
        />
        <span v-if="errors.password" class="text-xs text-destructive">
          {{ errors.password }}
        </span>
      </div>
    </div>

    <div class="my-5 flex items-center justify-between">
      <Checkbox v-model:checked="rememberMe">
        <span class="text-sm text-muted-foreground">
          {{ $t('authentication.rememberMe') }}
        </span>
      </Checkbox>
    </div>

    <Button
      :loading="authStore.loginLoading"
      block
      size="large"
      theme="primary"
      type="submit"
    >
      {{ $t('common.login') }}
    </Button>
  </form>
</template>
