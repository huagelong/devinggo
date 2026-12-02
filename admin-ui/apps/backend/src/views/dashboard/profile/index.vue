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
  Timeline,
  TimelineItem,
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
  <Page>
    <div class="flex flex-col gap-4">
      <!-- Profile Summary Header -->
      <div
        class="flex flex-wrap items-center gap-5 rounded-lg border border-border bg-card px-6 py-5"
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
          class="group relative flex h-16 w-16 shrink-0 cursor-pointer items-center justify-center overflow-hidden rounded-full bg-primary/10 ring-2 ring-primary/20 transition hover:ring-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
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
              {{ userInfoForm.nickname || userInfoForm.username }}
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
            {{ userInfoForm.signed || userInfoForm.email || userInfoForm.username }}
          </p>
        </div>
      </div>

      <!-- Two-Column Content -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <!-- Left: Profile & Security -->
        <div
          class="rounded-lg border border-border bg-card p-5"
        >
          <Tabs v-model:value="leftTab">
            <TabPanel value="info" :label="$t('page.profile.personalInfo')">
              <div class="pt-5">
                <Form
                  :colon="false"
                  :data="userInfoForm"
                  label-align="left"
                  label-width="100px"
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
                  <FormItem>
                    <Button :loading="infoSaving" theme="primary" type="submit">
                      {{ $t('page.profile.save') }}
                    </Button>
                  </FormItem>
                </Form>
              </div>
            </TabPanel>

            <TabPanel value="security" :label="$t('page.profile.securitySetting')">
              <div class="pt-5">
                <Form
                  :colon="false"
                  :data="securityForm"
                  :rules="securityRules"
                  label-align="left"
                  label-width="100px"
                  @submit="handleUpdatePassword"
                >
                  <FormItem :label="$t('page.profile.oldPassword')" name="oldPassword">
                    <Input
                      type="password"
                      v-model="securityForm.oldPassword"
                      :placeholder="$t('page.profile.placeholder.oldPassword')"
                    />
                  </FormItem>
                  <FormItem :label="$t('page.profile.newPassword')" name="newPassword">
                    <Input
                      type="password"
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
                      v-model="securityForm.newPasswordConfirmation"
                      :placeholder="$t('page.profile.placeholder.confirmPassword')"
                    />
                  </FormItem>
                  <FormItem>
                    <Button :loading="pwdSaving" theme="primary" type="submit">
                      {{ $t('page.profile.save') }}
                    </Button>
                  </FormItem>
                </Form>
              </div>
            </TabPanel>
          </Tabs>
        </div>

        <!-- Right: Activity Logs -->
        <div
          class="rounded-lg border border-border bg-card p-5"
        >
          <Tabs v-model:value="rightTab">
            <TabPanel value="loginLog" :label="$t('page.profile.loginLog')">
              <div class="max-h-[420px] overflow-y-auto pt-5">
                <Timeline v-if="loginLogs.length > 0">
                  <TimelineItem
                    v-for="log in loginLogs"
                    :key="log.id"
                    :theme="log.status === 1 ? 'primary' : 'error'"
                  >
                    <div class="text-sm font-medium tabular-nums text-foreground">
                      {{
                        $t('page.profile.loginLogTemplate', [
                          log.login_time || log.created_at,
                          log.status === 1
                            ? $t('page.profile.loginSuccess')
                            : $t('page.profile.loginFailed'),
                        ])
                      }}
                    </div>
                    <div class="mt-1 text-xs text-muted-foreground">
                      {{ $t('page.profile.ipLocation') }}:
                      {{ log.ip_location || $t('page.profile.unknown') }} ·
                      {{ $t('page.profile.os') }}:
                      {{ log.os || $t('page.profile.unknown') }}
                    </div>
                  </TimelineItem>
                </Timeline>
                <div v-else class="py-10 text-center text-sm text-muted-foreground">
                  {{ $t('page.profile.noLogs') }}
                </div>
              </div>
            </TabPanel>

            <TabPanel value="opLog" :label="$t('page.profile.operLog')">
              <div class="max-h-[420px] overflow-y-auto pt-5">
                <Timeline v-if="operationLogs.length > 0">
                  <TimelineItem
                    v-for="log in operationLogs"
                    :key="log.id"
                    theme="primary"
                  >
                    <div class="text-sm font-medium text-foreground">
                      {{
                        $t('page.profile.operLogTemplate', [
                          log.created_at,
                          log.service_name || $t('page.profile.operated'),
                        ])
                      }}
                    </div>
                    <div class="mt-1 text-xs text-muted-foreground">
                      {{ $t('page.profile.ipLocation') }}:
                      {{ log.ip_location || $t('page.profile.unknown') }} ·
                      {{ $t('page.profile.method') }}: {{ log.method }} ·
                      {{ $t('page.profile.path') }}: {{ log.router }}
                    </div>
                  </TimelineItem>
                </Timeline>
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
