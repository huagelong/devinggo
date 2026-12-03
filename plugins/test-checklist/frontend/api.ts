const port = (window as Window & { devinggo: MessagePort }).devinggo;
let sequence = 0;

export function callPlugin<T>(action: 'read' | 'write', input: unknown = null): Promise<T> {
  const request = ++sequence;
  return new Promise((resolve, reject) => {
    function finish() {
      clearTimeout(timeout);
      port.removeEventListener('message', receive);
    }
    function receive({ data }: MessageEvent) {
      if (data?.type !== 'devinggo.result' || data.request !== request) return;
      finish();
      if (data.error) reject(new Error(data.error));
      else resolve(data.result as T);
    }
    const timeout = setTimeout(() => { finish(); reject(new Error('请求超时，请刷新后确认结果')); }, 20000);
    port.addEventListener('message', receive);
    port.start();
    port.postMessage({ type: 'devinggo.call', request, action, input });
  });
}
