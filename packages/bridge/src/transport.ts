import { fetchTransport, ipcURL } from "./ipc";
import type { IPCConfig } from "./types";

/** How a browser tab of `mygo dev` posts to Go (browser.ts). */
export interface Transport {
  /** Posts a message; an urgent one may overtake those waiting (ipc.ts). */
  post(message: string, urgent?: boolean): void;
  /** Posts File objects along with a message (WebView2). */
  postWithFiles?(message: string, files: FileList): void;
  /** The page is left, or shows again from the back-forward cache. */
  hide?(): void;
  show?(): void;
}

/** Where a browser tab of `mygo dev` finds its transport (browser-tab.ts),
 * which the bridge takes when its configuration names an endpoint. */
export const BROWSER_TRANSPORT = Symbol.for("mygo.browser");

/** What the bridge says to Go: the messages of one document. */
export interface Channel {
  /** JSON.stringify as it was when the bridge started. */
  stringify(value: unknown): string;
  /** Posts a message, with this document's secret in front of it. An urgent
   * one may overtake those waiting (ipc.ts). */
  post(message: string, urgent?: boolean): void;
  /** Posts File objects along with a message (WebView2). */
  postWithFiles?(message: string, files: FileList): void;
  /** Calls fn with each message the host posts as a web message (WebView2). */
  listen?(fn: (data: unknown) => void): void;
  /** The page is left, or shows again from the back/forward cache (ipc.ts). */
  hide?(): void;
  show?(): void;
}

/**
 * Connects the bridge to Go, and returns the channel its messages go through,
 * or null in a page without a handler.
 *
 * The document makes a secret and tells it to Go in a hello, which is the first
 * message it posts. The script runs at document start: before any script of the
 * page, so before the page can replace anything the bridge calls, and before
 * the page has an iframe, which could post a hello of its own. Go takes the
 * first hello after the main frame commits a navigation and ignores the rest,
 * and it ignores a message that does not start with the secret it took. The
 * handler is reachable from every frame, so the secret is all that tells the
 * bridge from a page or a frame that posts directly.
 *
 * Everything the bridge calls with the secret is taken here, once: the handler's
 * postMessage bound to the handler, JSON.stringify and crypto's
 * getRandomValues. A page that replaces them later, or looks one up again on
 * the handler, gets nothing; a bound function calls its target without looking
 * anything up.
 *
 * A browser tab of `mygo dev` (endpoint set) has no handler and says no hello:
 * Go served it the bridge with the secret of the tab's session (tabSecret),
 * which its messages carry instead.
 */
export function connect(w: any, ipc?: IPCConfig, endpoint?: string, tabSecret?: string): Channel | null {
  if (endpoint) {
    const tab: Transport | undefined = w[BROWSER_TRANSPORT]?.(endpoint, tabSecret);
    if (!tab) return null;
    return { stringify: w.JSON.stringify, post: (message, urgent) => tab.post(tabSecret + message, urgent) };
  }
  const handler = w.webkit?.messageHandlers?.mygo;
  const webview = w.chrome?.webview;
  const addListener: ((type: string, fn: (e: MessageEvent) => void) => void) | undefined =
    webview?.addEventListener?.bind(webview);
  let rawPost: (message: string) => void;
  let rawFiles: ((message: string, files: FileList) => void) | undefined;
  // With ipc, the messages go by fetch to the web view's handler of MyGo's
  // schemes, not to the script message handler (ipc.ts).
  let fetched: ReturnType<typeof fetchTransport> | undefined;
  // Android's web view: the host's JavaScript interface.
  const android = w.mygoAndroid;
  if (handler) {
    rawPost = handler.postMessage.bind(handler);
  } else if (android) {
    rawPost = android.postMessage.bind(android);
  } else if (webview) {
    rawPost = webview.postMessage.bind(webview);
    rawFiles = webview.postMessageWithAdditionalObjects?.bind(webview);
  } else {
    return null;
  }
  const post = rawPost;
  if (handler && ipc && typeof w.fetch === "function") {
    const url = ipcURL(ipc, w.location);
    // fetch is taken here too: a page that replaces it would read the secret.
    const doFetch: (url: string, init: RequestInit) => Promise<unknown> = w.fetch.bind(w);
    if (url) fetched = fetchTransport(url, post, doFetch);
  }
  const stringify: (value: unknown) => string = w.JSON.stringify;
  const random: (array: Uint8Array) => Uint8Array = w.crypto.getRandomValues.bind(w.crypto);

  const bytes = random(new Uint8Array(16));
  let secret = "";
  for (let i = 0; i < bytes.length; i++) secret += (bytes[i]! + 256).toString(16).slice(1);

  const hello = stringify({ t: "hello", k: secret });
  rawPost(hello);
  // WebKit restores a page from its back/forward cache on Back and Forward: the
  // main frame commits, so Go waits for a hello, and the document comes back as
  // it was, without running this script again. Say the secret it has once more.
  // A capturing listener, so it is ahead of any the page adds; an event a script
  // made (isTrusted false) is not the engine's. The page can stop neither this
  // nor learn from it: the hello goes to the handler captured above.
  w.addEventListener(
    "pageshow",
    (e: PageTransitionEvent) => {
      if (e.persisted && e.isTrusted) rawPost(hello);
    },
    true,
  );
  return {
    stringify,
    post: fetched ? (message, urgent) => fetched.post(secret + message, urgent) : (message) => rawPost(secret + message),
    hide: fetched && (() => fetched.hide()),
    show: fetched && (() => fetched.show()),
    postWithFiles: rawFiles && ((message, files) => rawFiles(secret + message, files)),
    // Windows delivers the host's messages as web messages, not scripts it runs
    // (see Window.flush): listened to with the function bound here, ahead of
    // any a page adds. WebView2 dispatches them with isTrusted false, so that
    // says nothing; a page that makes up a message only reaches what
    // __mygo.receive already reaches, and the host posts a reply only while the
    // page that asked is the window's.
    listen: addListener && ((fn) => addListener("message", (e: MessageEvent) => fn(e.data))),
  };
}
