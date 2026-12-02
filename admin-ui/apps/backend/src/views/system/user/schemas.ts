import type {
  ColumnOptionItem,
  UserActionDropdownItem,
  UserSearchFormModel,
  UserTableColumn,
} from './model';

import { $t } from '#/locales';

export function createUserSearchForm(): UserSearchFormModel {
  return {
    created_at: [],
    dept_ids: [],
    email: '',
    phone: '',
    post_id: undefined,
    role_id: undefined,
    status: undefined,
    user_type: undefined,
    username: '',
  };
}

export function createUserTableColumns(): UserTableColumn[] {
  return [
    {
      align: 'center',
      colKey: 'row-select',
      fixed: 'left',
      type: 'multiple',
      width: 48,
    },
    {
      align: 'left',
      colKey: 'username',
      ellipsis: true,
      fixed: 'left',
      title: $t('system.user.username'),
      width: 136,
    },
    {
      align: 'center',
      colKey: 'avatar',
      title: $t('system.user.avatar'),
      width: 68,
    },
    {
      align: 'left',
      colKey: 'nickname',
      ellipsis: true,
      title: $t('system.user.nickname'),
      width: 128,
    },
    {
      align: 'left',
      colKey: 'dept_name',
      ellipsis: true,
      title: $t('system.user.dept'),
      width: 132,
    },
    {
      align: 'left',
      colKey: 'role_name',
      ellipsis: true,
      title: $t('system.user.role'),
      width: 140,
    },
    {
      align: 'left',
      colKey: 'phone',
      ellipsis: true,
      title: $t('system.user.phone'),
      width: 132,
    },
    {
      align: 'left',
      colKey: 'post_name',
      ellipsis: true,
      title: $t('system.user.post'),
      width: 112,
    },
    {
      align: 'left',
      colKey: 'email',
      ellipsis: true,
      title: $t('system.user.email'),
      width: 176,
    },
    {
      align: 'center',
      colKey: 'status',
      title: $t('common.status'),
      width: 88,
    },
    {
      align: 'center',
      colKey: 'user_type',
      ellipsis: true,
      title: $t('system.user.userType'),
      width: 104,
    },
    {
      align: 'left',
      colKey: 'created_at',
      title: $t('system.user.registerTime'),
      width: 168,
    },
    {
      align: 'center',
      colKey: 'action',
      fixed: 'right',
      title: $t('common.action'),
      width: 200,
    },
  ];
}

export function createUserColumnOptions(
  columns: UserTableColumn[],
): ColumnOptionItem[] {
  return columns
    .filter((column) => column.colKey !== 'row-select' && column.title)
    .map((column) => ({
      label: String(column.title),
      value: String(column.colKey),
    }));
}

export const userActionDropdownOptions: UserActionDropdownItem[] = [
  { content: $t('system.user.resetPassword'), value: 'reset_password' },
  { content: $t('system.user.clearCache'), value: 'clear_cache' },
  { content: $t('system.user.setHome'), value: 'set_homepage' },
];
