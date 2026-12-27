(() => {
  const meta = (name) => document.querySelector(`meta[name="mercury-${name}"]`).content;
  const release = meta("release");
  const environment = meta("environment");
  const cleanUrl = (value) => {
    try {
      const url = new URL(value, location.origin);
      return /^https?:$/.test(url.protocol) ? url.origin + url.pathname : undefined;
    } catch {
      return undefined;
    }
  };
  let sent = 0;
  window.sentryOnLoad = () => {
    try {
      Sentry.init({
        release,
        environment,
        sendDefaultPii: false,
        autoSessionTracking: false,
        sendClientReports: false,
        sampleRate: environment === "production" ? 0.25 : 1,
        tracesSampleRate: 0,
        replaysSessionSampleRate: 0,
        replaysOnErrorSampleRate: 0,
        maxBreadcrumbs: 0,
        integrations: (defaults) => defaults.filter((item) =>
          ["GlobalHandlers", "InboundFilters", "Dedupe", "BrowserApiErrors"].includes(item.name)),
        beforeSend(event) {
          if (sent >= 5 || !event.exception?.values?.length) return null;
          sent += 1;
          return {
            event_id: event.event_id,
            timestamp: event.timestamp,
            platform: "javascript",
            level: "error",
            release,
            environment,
            tags: { project: "project-mercury" },
            request: { url: cleanUrl(location.href) },
            exception: {
              values: event.exception.values.slice(0, 1).map((error) => ({
                type: /^(Error|TypeError|ReferenceError|SyntaxError|RangeError|URIError|EvalError|AggregateError)$/.test(error.type)
                  ? error.type : "Error",
                value: "Browser error. Message omitted for privacy.",
                stacktrace: {
                  frames: (error.stacktrace?.frames || []).slice(-20).map((frame) => ({
                    filename: cleanUrl(frame.filename),
                    lineno: frame.lineno,
                    colno: frame.colno,
                    in_app: frame.in_app,
                  })),
                },
              })),
            },
          };
        },
      });
    } catch {
      console.warn("Mercury error reporting could not start.");
    }
  };
  const loader = document.createElement("script");
  loader.src = "https://js.sentry-cdn.com/6615a621d9cbea0470f7db6d7792eb31.min.js";
  loader.async = true;
  loader.crossOrigin = "anonymous";
  // Buffer the first exceptions locally until Sentry's lazy loader can take
  // over. A healthy visit makes no third-party request for error reporting.
  const pending = [];
  const waiting = new AbortController();
  function report(event) {
    if (pending.length >= 5) return;
    const error = event.type === "error" ? event.error : event.reason;
    pending.push(error ?? new Error("Browser error"));
    if (pending.length === 1) document.head.append(loader);
  }
  loader.onload = () => {
    waiting.abort();
    for (const error of pending) window.Sentry?.captureException(error);
    pending.length = 0;
  };
  loader.onerror = () => {
    waiting.abort();
    pending.length = 0;
    console.warn("Mercury error reporting is unavailable.");
  };
  for (const type of ["error", "unhandledrejection"])
    window.addEventListener(type, report, { signal: waiting.signal });
})();
