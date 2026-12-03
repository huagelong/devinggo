import { defineComponent, h } from 'vue';

import { VbenIcon } from '@vben/common-ui';

/**
 * Unified Lucide icon wrappers (single icon system across Vben shell, dashboard, and TDesign views).
 */
function createLucideIcon(iconName: string, displayName: string) {
  return defineComponent({
    name: displayName,
    inheritAttrs: false,
    setup(_, { attrs }) {
      return () =>
        h(VbenIcon, {
          ...attrs,
          class: ['t-icon inline-block h-[1em] w-[1em] shrink-0', attrs.class],
          icon: iconName,
        });
    },
  });
}

export const AddIcon = createLucideIcon('lucide:plus', 'AddIcon');
export const AppIcon = createLucideIcon('lucide:layout-grid', 'AppIcon');
export const PlusIcon = createLucideIcon('lucide:plus', 'PlusIcon');
export const BrowseIcon = createLucideIcon('lucide:eye', 'BrowseIcon');
export const CaretDownSmallIcon = createLucideIcon('lucide:chevron-down', 'CaretDownSmallIcon');
export const CaretRightSmallIcon = createLucideIcon('lucide:chevron-right', 'CaretRightSmallIcon');
export const ChevronDownIcon = createLucideIcon('lucide:chevron-down', 'ChevronDownIcon');
export const ChevronUpIcon = createLucideIcon('lucide:chevron-up', 'ChevronUpIcon');
export const CodeIcon = createLucideIcon('lucide:code-2', 'CodeIcon');
export const CpuIcon = createLucideIcon('lucide:cpu', 'CpuIcon');
export const DeleteIcon = createLucideIcon('lucide:trash-2', 'DeleteIcon');
export const RecycleBinIcon = createLucideIcon('lucide:archive-restore', 'RecycleBinIcon');
export const DesktopIcon = createLucideIcon('lucide:monitor', 'DesktopIcon');
export const DownloadIcon = createLucideIcon('lucide:download', 'DownloadIcon');
export const EditIcon = createLucideIcon('lucide:pencil', 'EditIcon');
export const ErrorCircleFilledIcon = createLucideIcon('lucide:alert-circle', 'ErrorCircleFilledIcon');
export const ExportIcon = createLucideIcon('lucide:download', 'ExportIcon');
export const FileIcon = createLucideIcon('lucide:file', 'FileIcon');
export const FolderIcon = createLucideIcon('lucide:folder', 'FolderIcon');
export const FolderZipIcon = createLucideIcon('lucide:file-archive', 'FolderZipIcon');
export const FullscreenExitIcon = createLucideIcon('lucide:minimize-2', 'FullscreenExitIcon');
export const FullscreenIcon = createLucideIcon('lucide:maximize-2', 'FullscreenIcon');
export const HistoryIcon = createLucideIcon('lucide:history', 'HistoryIcon');
export const ImageIcon = createLucideIcon('lucide:image', 'ImageIcon');
export const InfoCircleIcon = createLucideIcon('lucide:info', 'InfoCircleIcon');
export const MoreIcon = createLucideIcon('lucide:more-horizontal', 'MoreIcon');
export const MusicIcon = createLucideIcon('lucide:music', 'MusicIcon');
export const PlayIcon = createLucideIcon('lucide:play', 'PlayIcon');
export const RefreshIcon = createLucideIcon('lucide:refresh-cw', 'RefreshIcon');
export const RollbackIcon = createLucideIcon('lucide:undo-2', 'RollbackIcon');
export const SearchIcon = createLucideIcon('lucide:search', 'SearchIcon');
export const ServerIcon = createLucideIcon('lucide:server', 'ServerIcon');
export const SettingIcon = createLucideIcon('lucide:settings', 'SettingIcon');
export const UploadIcon = createLucideIcon('lucide:upload', 'UploadIcon');
export const UserIcon = createLucideIcon('lucide:user', 'UserIcon');
export const VideoIcon = createLucideIcon('lucide:video', 'VideoIcon');
