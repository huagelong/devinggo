type Call = (action: 'read' | 'write', input: unknown) => Promise<{ result: unknown }>;

// The signed document creates the channel before running the plugin scripts.
// Only this document receives the one-time challenge through srcdoc.
export function createBridge(html: string, call: Call, getWindow: () => Window | null | undefined, onModalChange?: (open: boolean) => void) {
  const token = Array.from(crypto.getRandomValues(new Uint32Array(4)), n => n.toString(16).padStart(8, '0')).join('');
  let port: MessagePort | undefined;
  let firstLoad = true;
  const bootstrap = `<script>(() => {
    const channel = new MessageChannel();
    window.devinggo = channel.port1;
    parent.postMessage({type:'devinggo.connect', token:'${token}'}, '*', [channel.port2]);
    const visibleMask = () => [...document.querySelectorAll('.t-dialog__mask')].reverse().find(mask => mask.getClientRects().length);
    let open = false;
    const observer = new MutationObserver(() => {
      const visible = Boolean(visibleMask());
      if (visible !== open) {
        open = visible;
        channel.port1.postMessage({type:'devinggo.modal', open});
      }
    });
    observer.observe(document.documentElement, {subtree:true, childList:true, attributes:true, attributeFilter:['class','style','hidden']});
    channel.port1.addEventListener('message', ({data}) => {
      if (data?.type !== 'devinggo.backdrop-click') return;
      const position = visibleMask()?.closest('.t-dialog__ctx')?.querySelector('.t-dialog__position');
      if (position) for (const type of ['mousedown','mouseup','click']) position.dispatchEvent(new MouseEvent(type,{bubbles:true}));
    });
    channel.port1.start();
    addEventListener('pagehide', () => { observer.disconnect(); channel.port1.close(); }, {once:true});
  })();<\/script>`;
  const policy = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; form-action 'none'; base-uri 'none'">`;
  function dispose() {
    window.removeEventListener('message', connect);
    port?.close();
    port = undefined;
    onModalChange?.(false);
  }
  function connect(event: MessageEvent) {
    if (event.origin !== 'null' || event.source !== getWindow() || event.data?.type !== 'devinggo.connect' || event.data.token !== token || event.ports.length !== 1) return;
    window.removeEventListener('message', connect);
    const connection = event.ports[0]!;
    port = connection;
    connection.onmessage = async ({ data }) => {
      if (port !== connection) return;
      if (data?.type === 'devinggo.modal' && typeof data.open === 'boolean') {
        onModalChange?.(data.open);
        return;
      }
      if (data?.type !== 'devinggo.call' || !Number.isSafeInteger(data.request) || !['read','write'].includes(data.action)) return;
      const reply = { type: 'devinggo.result', request: data.request };
      try {
        const response = await call(data.action, data.input);
        if (port === connection) connection.postMessage({ ...reply, result: response.result });
      } catch (err) {
        if (port === connection) connection.postMessage({ ...reply, error: String(err) });
      }
    };
  }
  window.addEventListener('message', connect);
  return { html: `<!doctype html>${policy}${bootstrap}${html}`, dispose, backdropClick() { port?.postMessage({type:'devinggo.backdrop-click'}); }, loaded() {
    if (!firstLoad) dispose();
    firstLoad = false;
  } };
}
