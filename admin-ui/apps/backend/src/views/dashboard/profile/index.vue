<script setup lang="ts">
import type { LogApi } from '#/api/system/log';
import type { FormRules, SubmitContext } from 'tdesign-vue-next';

import { computed, onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { useUserStore } from '@vben/stores';

import {
  Button,
  Form,
  FormItem,
  Input,
  MessagePlugin,
  TabPanel,
  Tabs,
  Tag,
  Textarea,
} from 'tdesign-vue-next';

import {
  getLoginLogListApi,
  getOperationLogListApi,
  modifyPasswordApi,
  updateUserInfoApi,
} from '#/api/core/profile';
import { getSystemInfoApi } from '#/api/core/user';
import { uploadImageFileApi } from '#/api/system/upload';
import { $t } from '#/locales';
import { encryptPassword } from '#/store/auth';
import { logger } from '#/utils/logger';

const userStore = useUserStore();

const leftTab = ref('info');
const rightTab = ref('loginLog');
const infoSaving = ref(false);
const pwdSaving = ref(false);
const avatarUploading = ref(false);
const fileInputRef = ref<HTMLInputElement>();

const userInfoForm = reactive({
  username: '',
  nickname: '',
  phone: '',
  email: '',
  signed: '',
  avatar: '',
});

const editableKeys = ['nickname', 'phone', 'email', 'signed'] as const;
const savedProfile = ref<Pick<typeof userInfoForm, (typeof editableKeys)[number]>>();
const hasChanges = computed(() => savedProfile.value && editableKeys.some(key => userInfoForm[key] !== savedProfile.value?.[key]));

function discardChanges() {
  if (savedProfile.value) Object.assign(userInfoForm, savedProfile.value);
}

const securityForm = reactive({
  oldPassword: '',
  newPassword: '',
  newPasswordConfirmation: '',
});

const securityRules = computed<FormRules>(() => ({
  oldPassword: [
    {
      required: true,
      message: $t('page.profile.placeholder.oldPassword'),
      type: 'error',
    },
  ],
  newPassword: [
    {
      required: true,
      message: $t('page.profile.placeholder.newPassword'),
      type: 'error',
    },
    {
      min: 6,
      message: $t('common.passwordMinLength'),
      type: 'error',
    },
  ],
  newPasswordConfirmation: [
    {
      required: true,
      message: $t('page.profile.placeholder.confirmPassword'),
      type: 'error',
    },
    {
      validator: (val: unknown) => val === securityForm.newPassword,
      message: $t('common.passwordMismatch'),
      type: 'error',
    },
  ],
}));

const loginLogs = ref<LogApi.LoginLogItem[]>([]);
const operationLogs = ref<LogApi.OperLogItem[]>([]);

function groupByDay<T>(rows: T[], getStamp: (row: T) => string | undefined) {
  const groups = new Map<string, { row: T; time: string }[]>();
  for (const row of rows) {
    const stamp = getStamp(row) || '';
    const [day, time] = stamp.split(/[T ]/);
    const key = day || $t('page.profile.unknown');
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key)!.push({ row, time: time?.slice(0, 8) || '—' });
  }
  return groups;
}
const loginDays = computed(() => groupByDay(loginLogs.value, row => row.login_time || row.created_at));
const operationDays = computed(() => groupByDay(operationLogs.value, row => row.created_at));

async function fetchUserInfo() {
  try {
    const res = await getSystemInfoApi();
    if (res && res.user) {
      userInfoForm.username = res.user.username || '';
      userInfoForm.nickname = res.user.nickname || '';
      userInfoForm.phone = res.user.phone || '';
      userInfoForm.email = res.user.email || '';
      userInfoForm.signed = res.user.signed || '';
      userInfoForm.avatar = res.user.avatar || '';
      const { nickname, phone, email, signed } = userInfoForm;
      savedProfile.value = { nickname, phone, email, signed };
    }
  } catch (error) {
    logger.error($t('common.profileUpdateFailed'), error);
  }
}

async function handleUpdateInfo() {
  infoSaving.value = true;
  try {
    await updateUserInfoApi({
      nickname: userInfoForm.nickname,
      phone: userInfoForm.phone,
      email: userInfoForm.email,
      signed: userInfoForm.signed,
    });
    MessagePlugin.success($t('common.profileUpdateSuccess'));
    await fetchUserInfo();
  } catch (error) {
    logger.error(error);
    MessagePlugin.error($t('common.profileUpdateFailed'));
  } finally {
    infoSaving.value = false;
  }
}

async function handleUpdatePassword(context: SubmitContext) {
  if (context.validateResult !== true) {
    return;
  }
  if (securityForm.newPassword !== securityForm.newPasswordConfirmation) {
    MessagePlugin.error($t('common.passwordMismatch'));
    return;
  }
  pwdSaving.value = true;
  try {
    const encrypted = {
      oldPassword: await encryptPassword(securityForm.oldPassword),
      newPassword: await encryptPassword(securityForm.newPassword),
      newPasswordConfirmation: await encryptPassword(
        securityForm.newPasswordConfirmation,
      ),
    };
    await modifyPasswordApi(encrypted);
    MessagePlugin.success($t('common.passwordChangeSuccess'));
    securityForm.oldPassword = '';
    securityForm.newPassword = '';
    securityForm.newPasswordConfirmation = '';
  } catch (error) {
    logger.error($t('common.passwordChangeFailed'), error);
    MessagePlugin.error($t('common.passwordChangeFailed'));
  } finally {
    pwdSaving.value = false;
  }
}

function triggerUpload() {
  fileInputRef.value?.click();
}

async function handleFileChange(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = '';
  if (!file) return;
  avatarUploading.value = true;
  try {
    const res = await uploadImageFileApi(file);
    if (res && res.url) {
      userInfoForm.avatar = res.url;
      await updateUserInfoApi({ avatar: res.url });
      userStore.setUserInfo({
        ...userStore.userInfo,
        avatar: res.url,
      } as Parameters<typeof userStore.setUserInfo>[0]);
      MessagePlugin.success($t('common.avatarUploadSuccess'));
    }
  } catch (error) {
    logger.error($t('common.uploadFailed'), error);
    MessagePlugin.error($t('common.avatarUploadFailed'));
  } finally {
    avatarUploading.value = false;
  }
}

async function fetchLogs() {
  try {
    const [loginRes, opRes] = await Promise.all([
      getLoginLogListApi({ page: 1, pageSize: 10 }),
      getOperationLogListApi({ page: 1, pageSize: 10 }),
    ]);
    if (loginRes?.items) {
      loginLogs.value = loginRes.items;
    }
    if (opRes?.items) {
      operationLogs.value = opRes.items;
    }
  } catch (error) {
    logger.error($t('common.logFetchFailed'), error);
  }
}

onMounted(() => {
  void fetchUserInfo();
  void fetchLogs();
});
</script>

<template>
  <Page auto-content-height>
    <div class="account-page dg-workbench flex min-h-full flex-col">
      <!-- Profile Summary Header -->
      <div
        class="account-identity dg-workbench-panel"
      >
        <input
          ref="fileInputRef"
          type="file"
          accept="image/*"
          class="hidden"
          @change="handleFileChange"
        />

        <button
          type="button"
          :disabled="avatarUploading"
          :aria-label="$t('page.profile.localUpload')"
          class="group relative flex h-14 w-14 shrink-0 cursor-pointer items-center justify-center overflow-hidden rounded-xl bg-primary/10 ring-1 ring-primary/20 transition hover:ring-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          @click="triggerUpload"
        >
          <img
            v-if="userInfoForm.avatar"
            :src="userInfoForm.avatar"
            :alt="userInfoForm.nickname || userInfoForm.username"
            class="h-full w-full object-cover"
          />
          <span v-else class="text-xl font-semibold text-primary">
            {{
              (userInfoForm.nickname || userInfoForm.username || 'U')
                .charAt(0)
                .toUpperCase()
            }}
          </span>
          <span
            class="absolute inset-0 flex items-center justify-center bg-slate-900/60 text-xs font-medium text-white opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100"
          >
            {{ $t('page.profile.localUpload') }}
          </span>
        </button>

        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2.5">
            <h2 class="text-lg font-semibold tracking-tight text-foreground">
              {{ savedProfile?.nickname || userInfoForm.username }}
            </h2>
            <Tag
              v-for="role in userStore.userInfo?.roles"
              :key="role"
              theme="primary"
              variant="light"
              size="small"
            >
              {{ role === 'superAdmin' ? $t('page.profile.superAdmin') : role }}
            </Tag>
          </div>
          <p class="mt-1 text-sm text-muted-foreground">
            {{ $t('page.profile.username') }} · {{ userInfoForm.username }}
          </p>
        </div>
      </div>

      <!-- Two-Column Content -->
      <div class="account-body flex-1">
        <!-- Left: Profile & Security -->
        <div
          class="dg-workbench-panel account-editor"
        >
          <Tabs v-model:value="leftTab" class="profile-tabs">
            <TabPanel value="info" :label="$t('page.profile.personalInfo')">
              <div class="pt-5">
                <Form
                  :colon="false"
                  class="contact-fields"
                  :data="userInfoForm"
                  label-align="top"
                  @submit="handleUpdateInfo"
                >
                  <FormItem :label="$t('page.profile.username')" name="username">
                    <Input v-model="userInfoForm.username" disabled />
                  </FormItem>
                  <FormItem :label="$t('page.profile.nickname')" name="nickname">
                    <Input
                      v-model="userInfoForm.nickname"
                      :placeholder="$t('page.profile.placeholder.nickname')"
                    />
                  </FormItem>
                  <FormItem :label="$t('page.profile.phone')" name="phone">
                    <Input
                      v-model="userInfoForm.phone"
                      :placeholder="$t('page.profile.placeholder.phone')"
                    />
                  </FormItem>
                  <FormItem :label="$t('page.profile.email')" name="email">
                    <Input
                      v-model="userInfoForm.email"
                      :placeholder="$t('page.profile.placeholder.email')"
                    />
                  </FormItem>
                  <FormItem :label="$t('page.profile.personalSign')" name="signed">
                    <Textarea
                      v-model="userInfoForm.signed"
                      :placeholder="$t('page.profile.placeholder.personalSign')"
                      :maxlength="255"
                      :autosize="{ minRows: 3, maxRows: 5 }"
                    />
                  </FormItem>
                  <FormItem class="account-actions">
                    <span class="change-status" role="status">{{ hasChanges ? $t('page.profile.unsaved') : '' }}</span>
                    <Button v-if="hasChanges" :disabled="infoSaving" type="button" variant="outline" @click="discardChanges">{{ $t('page.profile.discard') }}</Button>
                    <Button :loading="infoSaving" :disabled="!hasChanges" theme="primary" type="submit">{{ $t('page.profile.saveChanges') }}</Button>
                  </FormItem>
                </Form>
              </div>
            </TabPanel>

            <TabPanel value="security" :label="$t('page.profile.securitySetting')">
              <div class="pt-5">
                <Form
                  :colon="false"
                  class="security-fields"
                  :data="securityForm"
                  :rules="securityRules"
                  label-align="top"
                  @submit="handleUpdatePassword"
                >
                  <FormItem :label="$t('page.profile.oldPassword')" name="oldPassword">
                    <Input
                      type="password"
                      autocomplete="current-password"
                      v-model="securityForm.oldPassword"
                      :placeholder="$t('page.profile.placeholder.oldPassword')"
                    />
                  </FormItem>
                  <FormItem :label="$t('page.profile.newPassword')" name="newPassword">
                    <Input
                      type="password"
                      autocomplete="new-password"
                      v-model="securityForm.newPassword"
                      :placeholder="$t('page.profile.placeholder.newPassword')"
                    />
                  </FormItem>
                  <FormItem
                    :label="$t('page.profile.confirmPassword')"
                    name="newPasswordConfirmation"
                  >
                    <Input
                      type="password"
                      autocomplete="new-password"
                      v-model="securityForm.newPasswordConfirmation"
                      :placeholder="$t('page.profile.placeholder.confirmPassword')"
                    />
                  </FormItem>
                  <FormItem>
                    <Button :loading="pwdSaving" theme="primary" type="submit">
                      {{ $t('page.profile.changePassword') }}
                    </Button>
                  </FormItem>
                </Form>
              </div>
            </TabPanel>
          </Tabs>
        </div>

        <!-- Right: Activity Logs -->
        <div
          class="dg-workbench-panel account-activity"
        >
          <header class="activity-heading"><h2>{{ $t('page.profile.accountActivity') }}</h2><span>{{ $t('page.profile.latestTen') }}</span></header>
          <Tabs v-model:value="rightTab" class="profile-tabs">
            <TabPanel value="loginLog" :label="$t('page.profile.loginLog')">
              <div class="max-h-[420px] overflow-y-auto pt-5">
                <div v-if="loginLogs.length">
                  <section v-for="[day, entries] in loginDays" :key="day">
                    <h3 class="log-day">{{ day }}</h3>
                    <ul><li v-for="{ row, time } in entries" :key="row.id" class="log-row">
                      <time>{{ time }}</time><span class="login-result" :class="{ failed: row.status !== 1 }">{{ $t(row.status === 1 ? 'page.profile.loginSuccess' : 'page.profile.loginFailed') }}</span>
                      <span>{{ row.os || '—' }}</span><span>{{ row.ip_location || '—' }}</span>
                      <details v-if="row.status !== 1 && row.message" class="log-detail"><summary>{{ $t('page.profile.failureReason') }}</summary>{{ row.message }}</details>
                    </li></ul>
                  </section>
                </div>
                <div v-else class="py-10 text-center text-sm text-muted-foreground">
                  {{ $t('page.profile.noLogs') }}
                </div>
              </div>
            </TabPanel>

            <TabPanel value="opLog" :label="$t('page.profile.operLog')">
              <div class="max-h-[420px] overflow-y-auto pt-5">
                <div v-if="operationLogs.length">
                  <section v-for="[day, entries] in operationDays" :key="day">
                    <h3 class="log-day">{{ day }}</h3>
                    <ul><li v-for="{ row, time } in entries" :key="row.id" class="log-row">
                      <time>{{ time }}</time><span>{{ row.service_name || $t('page.profile.operated') }}</span>
                      <span>{{ row.method || '—' }}</span><span>{{ row.ip_location || '—' }}</span>
                      <span class="log-detail">{{ row.router }}</span>
                    </li></ul>
                  </section>
                </div>
                <div v-else class="py-10 text-center text-sm text-muted-foreground">
                  {{ $t('page.profile.noLogs') }}
                </div>
              </div>
            </TabPanel>
          </Tabs>
        </div>
      </div>
    </div>
  </Page>
</template>

<style scoped>
.account-page {
  width: 100%;
  min-width: 0;
  container-type: inline-size;
}
.account-identity { display: flex; align-items: center; gap: 16px; }
.account-body { display: grid; gap: 16px; grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr); }
.activity-heading { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
.activity-heading h2 { font-size: 16px; font-weight: 600; }
.activity-heading span, .change-status { color: hsl(var(--muted-foreground)); font-size: 12px; }
.contact-fields { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 20px 16px; }
.contact-fields :deep(.t-form__item) { margin: 0; min-width: 0; }
.contact-fields :deep(.t-form__item:nth-last-child(-n+2)) { grid-column: 1 / -1; }
.account-actions { border-top: 1px solid hsl(var(--border)); padding-top: 16px; }
.account-actions :deep(.t-form__controls-content) { display: flex; gap: 8px; justify-content: flex-end; flex-wrap: wrap; }
.change-status { margin-inline-end: auto; }
.login-result { display: inline-flex; align-items: baseline; gap: 6px; }
.login-result::before { content: ''; align-self: center; flex: none; width: 6px; height: 6px; background: var(--td-success-color); border-radius: 50%; }
.login-result.failed { color: var(--td-error-color); }
.login-result.failed::before { background: currentColor; }
@container (max-width: 840px) { .account-body { grid-template-columns: 1fr; } }
@container (max-width: 520px) { .contact-fields { grid-template-columns: 1fr; } .account-identity { padding: 16px; } }

.profile-tabs { container-type: inline-size; }
.profile-tabs :deep(.t-tabs__nav-container::after), .profile-tabs :deep(.t-tabs__bar) { display: none; }
.profile-tabs :deep(.t-tabs__nav-wrap) { padding: 3px; border-radius: 8px; background: hsl(var(--muted)); }
.profile-tabs :deep(.t-tabs__nav-item.t-size-m) { height: 30px; line-height: 20px; padding: 0; border-radius: 6px; }
.profile-tabs :deep(.t-tabs__nav-item-wrapper) { height: 100%; margin: 0; padding-inline: 12px; }
.profile-tabs :deep(.t-tabs__nav-item.t-is-active) { background: hsl(var(--card)); color: hsl(var(--foreground)); box-shadow: inset 0 0 0 1px hsl(var(--border)); }
.profile-tabs :deep(.t-tabs__nav-item:focus-visible) { outline: 2px solid hsl(var(--primary)); outline-offset: -2px; }
.log-day { padding-block: 8px; font-size: 12px; color: hsl(var(--muted-foreground)); }
.log-row { display: grid; grid-template-columns: 6em 1.15fr 1fr 1fr; align-items: baseline; gap: 4px 12px; border-top: 1px solid hsl(var(--border)); padding-block: 10px; font-size: 14px; overflow-wrap: anywhere; }
.log-row time { font-variant-numeric: tabular-nums; }
.log-detail { grid-column: 2 / -1; color: hsl(var(--muted-foreground)); font-size: 12px; }
.log-detail summary { cursor: pointer; }
@container (max-width: 420px) { .log-row { grid-template-columns: 6em 1fr; } }
</style>
