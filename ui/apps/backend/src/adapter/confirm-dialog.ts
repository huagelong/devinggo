import { shallowReactive } from 'vue';

type ConfirmButton = { content: string; theme?: 'danger'; loading?: boolean };
interface ConfirmOptions {
  header: string;
  body: string;
  theme?: 'danger' | 'warning' | 'info';
  confirmBtn?: ConfirmButton;
  onConfirm: () => void | Promise<void>;
  onCancel?: () => void;
  onClose?: () => void;
}

export const confirmations = shallowReactive<Array<ReturnType<typeof createConfirmation>>>([]);
let nextId = 0;
function createConfirmation(options: ConfirmOptions) {
  const state = shallowReactive({ ...options, id: ++nextId, pending: false });
  function hide() {
    const index = confirmations.findIndex(item => item.state.id === state.id);
    if (index >= 0) confirmations.splice(index, 1);
  }
  function cancel() {
    if (state.pending) return;
    (state.onCancel ?? state.onClose)?.();
    hide();
  }
  async function confirm() {
    if (state.pending) return;
    state.pending = true;
    try { await state.onConfirm(); }
    finally { state.pending = false; }
  }
  return { state, hide, cancel, confirm, update: (patch: Pick<ConfirmOptions, 'confirmBtn'>) => Object.assign(state, patch) };
}
export const dialog = {
  confirm(options: ConfirmOptions) {
    const request = createConfirmation(options);
    confirmations.push(request);
    return request;
  },
};
