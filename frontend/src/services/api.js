import axios from "axios";

const TOKENS = "vw_tokens";
export const tokens = {
  get: () => { try { return JSON.parse(localStorage.getItem(TOKENS)) || null; } catch { return null; } },
  set: (t) => { try { t ? localStorage.setItem(TOKENS, JSON.stringify(t)) : localStorage.removeItem(TOKENS); } catch { /* storage unavailable */ } },
};

export const api = axios.create({ baseURL: import.meta.env.VITE_API_URL || "/api/v1", timeout: 15000 });

api.interceptors.request.use((cfg) => {
  const t = tokens.get();
  if (t?.access_token) cfg.headers.Authorization = `Bearer ${t.access_token}`;
  return cfg;
});

let refreshing = null;
api.interceptors.response.use((r) => r, async (err) => {
  const orig = err.config;
  const t = tokens.get();
  if (err.response?.status === 401 && t?.refresh_token && !orig._retry && !orig.url.includes("/auth/")) {
    orig._retry = true;
    refreshing ||= axios.post((api.defaults.baseURL) + "/auth/refresh", { refresh_token: t.refresh_token })
      .then((r) => { tokens.set(r.data.data); return r.data.data; })
      .catch((e) => { tokens.set(null); window.dispatchEvent(new Event("vw-logout")); throw e; })
      .finally(() => { refreshing = null; });
    await refreshing;
    return api(orig);
  }
  return Promise.reject(err);
});

/** Unwraps the {data, meta} envelope returned by the Go API. */
export const get = (url, params) => api.get(url, { params }).then((r) => r.data);
export const post = (url, body, cfg) => api.post(url, body, cfg).then((r) => r.data);
export const put = (url, body) => api.put(url, body).then((r) => r.data);
export const patch = (url, body) => api.patch(url, body).then((r) => r.data);
export const del = (url) => api.delete(url).then((r) => r.data);
export const errMsg = (e) => e?.response?.data?.error?.message || e?.message || "Something went wrong";
