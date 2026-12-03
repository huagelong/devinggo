import { onScopeDispose, shallowRef } from 'vue';

import { logger } from '#/utils/logger';

/** Each section owns its result; a late response cannot replace a newer range. */
export function useOverviewSection<T>(
  fetchData: (signal: AbortSignal) => Promise<T>,
) {
  const data = shallowRef<T>();
  const status = shallowRef<'error' | 'loading' | 'ready'>('loading');
  let pending: AbortController | undefined;
  onScopeDispose(() => pending?.abort());

  async function load() {
    pending?.abort();
    pending = new AbortController();
    const { signal } = pending;
    data.value = undefined;
    status.value = 'loading';
    try {
      const result = await fetchData(signal);
      if (signal.aborted) return;
      data.value = result;
      status.value = 'ready';
    } catch (error) {
      if (signal.aborted) return;
      status.value = 'error';
      logger.error(error);
    }
  }

  return { data, load, status };
}
