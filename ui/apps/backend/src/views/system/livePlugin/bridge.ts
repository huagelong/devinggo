type Call = (action: 'read' | 'write', input: unknown) => Promise<{ result: unknown }>;

// The signed document creates the channel before running the plugin scripts.
// Only this document receives the one-time challenge through srcdoc.
export function createBridge(html: string, call: Call, getWindow: () => Window | null | undefined) {
  const token = Array.from(crypto.getRandomValues(new Uint32Array(4)), n => n.toString(16).padStart(8, '0')).join('');
  let port: MessagePort | undefined;
  let firstLoad = true;
  const bootstrap = `<script>(() => {
    const channel = new MessageChannel();
    window.devinggo = channel.port1;
    parent.postMessage({type:'devinggo.connect', token:'${token}'}, '*', [channel.port2]);
    addEventListener('pagehide', () => channel.port1.close(), {once:true});
  })();<\/script>`;
  const policy = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; form-action 'none'; base-uri 'none'">`;
  function dispose() {
    window.removeEventListener('message', connect);
    port?.close();
    port = undefined;
  }
  function connect(event: MessageEvent) {
    if (event.origin !== 'null' || event.source !== getWindow() || event.data?.type !== 'devinggo.connect' || event.data.token !== token || event.ports.length !== 1) return;
    window.removeEventListener('message', connect);
    const connection = event.ports[0]!;
    port = connection;
    connection.onmessage = async ({ data }) => {
      if (port !== connection || data?.type !== 'devinggo.call' || !Number.isSafeInteger(data.request) || !['read','write'].includes(data.action)) return;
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
  return { html: `<!doctype html>${policy}${bootstrap}${html}`, dispose, loaded() {
    if (!firstLoad) dispose();
    firstLoad = false;
  } };
}
