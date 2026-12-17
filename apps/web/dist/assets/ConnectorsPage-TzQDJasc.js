import { c as createLucideIcon, u as useLanguage, r as reactExports, j as jsxRuntimeExports, g as Badge, Y as Input, B as Button, ae as Plug, i as api, t as toast } from './index-Buloq2FD.js';
import { C as Card, c as CardContent, a as CardHeader, b as CardTitle, d as CardDescription } from './card-DQ1A9Z8J.js';
import { C as Checkbox } from './checkbox-CUV14acp.js';
import { L as Label } from './label-Dq_zGZQk.js';
import { S as Switch } from './switch-7oC30AMs.js';
import { T as TriangleAlert, S as Save } from './triangle-alert-B7dqe_ze.js';
import { C as CircleX } from './circle-x-D086VZlj.js';
import { W as Wifi } from './wifi-SxXGrJLL.js';

/**
 * @license lucide-react v0.475.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */


const __iconNode$3 = [
  ["circle", { cx: "12", cy: "12", r: "10", key: "1mglay" }],
  ["path", { d: "m9 12 2 2 4-4", key: "dzmm74" }]
];
const CircleCheck = createLucideIcon("CircleCheck", __iconNode$3);

/**
 * @license lucide-react v0.475.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */


const __iconNode$2 = [
  ["ellipse", { cx: "12", cy: "5", rx: "9", ry: "3", key: "msslwz" }],
  ["path", { d: "M3 5V19A9 3 0 0 0 21 19V5", key: "1wlel7" }],
  ["path", { d: "M3 12A9 3 0 0 0 21 12", key: "mv7ke4" }]
];
const Database = createLucideIcon("Database", __iconNode$2);

/**
 * @license lucide-react v0.475.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */


const __iconNode$1 = [
  ["line", { x1: "22", x2: "2", y1: "12", y2: "12", key: "1y58io" }],
  [
    "path",
    {
      d: "M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z",
      key: "oot6mr"
    }
  ],
  ["line", { x1: "6", x2: "6.01", y1: "16", y2: "16", key: "sgf278" }],
  ["line", { x1: "10", x2: "10.01", y1: "16", y2: "16", key: "1l4acy" }]
];
const HardDrive = createLucideIcon("HardDrive", __iconNode$1);

/**
 * @license lucide-react v0.475.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */


const __iconNode = [
  [
    "path",
    {
      d: "M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z",
      key: "4pj2yx"
    }
  ],
  ["path", { d: "M20 3v4", key: "1olli1" }],
  ["path", { d: "M22 5h-4", key: "1gvqau" }],
  ["path", { d: "M4 17v2", key: "vumght" }],
  ["path", { d: "M5 18H3", key: "zchphs" }]
];
const Sparkles = createLucideIcon("Sparkles", __iconNode);

const mediaTypeOptions = ["image", "video", "document", "audio"];
function ConnectorsPage() {
    const { t } = useLanguage();
    const [data, setData] = reactExports.useState(null);
    const [form, setForm] = reactExports.useState(null);
    const [tokenInput, setTokenInput] = reactExports.useState("");
    const [clearToken, setClearToken] = reactExports.useState(false);
    const [settings, setSettings] = reactExports.useState(null);
    const [saving, setSaving] = reactExports.useState(false);
    const [savingMedia, setSavingMedia] = reactExports.useState(false);
    const [testing, setTesting] = reactExports.useState(false);
    const [testResult, setTestResult] = reactExports.useState(null);
    const load = async () => {
        try {
            const [connRes, setRes] = await Promise.all([api.getConnectors(), api.getSettings()]);
            setData(connRes);
            setForm(connRes.crate);
            setSettings(setRes);
        }
        catch (err) {
            toast.error(err.message);
        }
    };
    reactExports.useEffect(() => {
        load();
    }, []);
    const handleSaveConnector = async (e) => {
        e.preventDefault();
        if (!form)
            return;
        setSaving(true);
        try {
            const res = await api.updateCrateConnector({
                enabled: form.enabled,
                base_url: form.base_url,
                bucket: form.bucket,
                prefix: form.prefix,
                fallback_local: form.fallback_local,
                media_types: form.media_types,
                token: tokenInput.trim() || undefined,
                clear_token: clearToken,
            });
            setForm(res.crate);
            setData((prev) => prev ? { ...prev, active_backend: res.active_backend, crate: res.crate } : prev);
            setTokenInput("");
            setClearToken(false);
            toast.success(t("connectors.savedToast"));
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setSaving(false);
        }
    };
    const handleTest = async () => {
        if (!form)
            return;
        setTesting(true);
        setTestResult(null);
        try {
            const res = await api.testCrateConnector({
                enabled: form.enabled,
                base_url: form.base_url,
                bucket: form.bucket,
                prefix: form.prefix,
                token: tokenInput.trim() || undefined,
                clear_token: clearToken,
            });
            setTestResult(res);
            if (res.ok) {
                toast.success(t("connectors.testSuccessToast"));
            }
            else {
                toast.error(res.message || t("connectors.testFailToast"));
            }
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setTesting(false);
        }
    };
    const handleSaveMediaSettings = async () => {
        if (!settings)
            return;
        setSavingMedia(true);
        try {
            const saved = await api.updateSettings(settings);
            setSettings(saved);
            setData((prev) => prev
                ? {
                    ...prev,
                    download_media_global: saved.download_media_global,
                    media_max_mb: saved.media_max_mb,
                }
                : prev);
            toast.success(t("connectors.mediaSettingsSaved"));
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setSavingMedia(false);
        }
    };
    const toggleMediaType = (mt, checked) => {
        if (!form)
            return;
        const next = checked
            ? Array.from(new Set([...form.media_types, mt]))
            : form.media_types.filter((x) => x !== mt);
        setForm({ ...form, media_types: next });
    };
    if (!data || !form || !settings) {
        return (jsxRuntimeExports.jsx("div", { className: "py-12 text-center text-sm text-muted-foreground", children: t("connectors.loading") }));
    }
    const mediaDisabledEverywhere = !settings.download_media_global && data.media_enabled_chats === 0;
    return (jsxRuntimeExports.jsxs("div", { className: "space-y-4", children: [jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-end gap-2", children: [jsxRuntimeExports.jsxs("span", { className: "text-xs text-muted-foreground", children: [t("connectors.activeBackend"), ":"] }), jsxRuntimeExports.jsx(Badge, { variant: data.active_backend === "crate" ? "success" : "secondary", children: data.active_backend === "crate"
                            ? t("connectors.backendCrate")
                            : t("connectors.backendLocal") })] }), jsxRuntimeExports.jsx(Card, { children: jsxRuntimeExports.jsxs(CardContent, { className: "pt-5 space-y-4", children: [mediaDisabledEverywhere && (jsxRuntimeExports.jsxs("div", { className: "flex items-start gap-2.5 rounded-lg border border-amber-500/40 bg-amber-500/10 p-3 text-xs text-amber-800 dark:text-amber-300", children: [jsxRuntimeExports.jsx(TriangleAlert, { className: "h-4 w-4 shrink-0 mt-0.5" }), jsxRuntimeExports.jsx("span", { children: t("connectors.downloadMediaWarning") })] })), jsxRuntimeExports.jsxs("div", { className: "flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between", children: [jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4 lg:justify-start", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.globalDownloadLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("connectors.globalDownloadDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: settings.download_media_global, onCheckedChange: (v) => setSettings({ ...settings, download_media_global: v }) })] }), jsxRuntimeExports.jsxs("div", { className: "flex flex-wrap items-end gap-3", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1 w-40", children: [jsxRuntimeExports.jsx(Label, { className: "text-xs", children: t("connectors.maxMbLabel") }), jsxRuntimeExports.jsx(Input, { type: "number", min: 1, max: 100, value: settings.media_max_mb, onChange: (e) => setSettings({ ...settings, media_max_mb: Number(e.target.value) || 20 }) })] }), jsxRuntimeExports.jsxs(Button, { type: "button", variant: "outline", disabled: savingMedia, onClick: handleSaveMediaSettings, children: [jsxRuntimeExports.jsx(Save, { className: "h-4 w-4" }), savingMedia ? t("connectors.saving") : t("connectors.applyMediaSettings")] })] })] })] }) }), jsxRuntimeExports.jsxs("div", { className: "grid gap-6 lg:grid-cols-12", children: [jsxRuntimeExports.jsxs(Card, { className: "lg:col-span-4 flex flex-col justify-between", children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-2", children: [jsxRuntimeExports.jsxs(CardTitle, { className: "text-base flex items-center gap-2", children: [jsxRuntimeExports.jsx(HardDrive, { className: "h-4 w-4 text-primary" }), " ", t("connectors.localCardTitle")] }), jsxRuntimeExports.jsx(Badge, { variant: data.active_backend === "local" ? "success" : "outline", children: data.active_backend === "local"
                                                    ? t("connectors.activeBadge")
                                                    : t("connectors.standbyBadge") })] }), jsxRuntimeExports.jsx(CardDescription, { children: t("connectors.localCardDesc") })] }), jsxRuntimeExports.jsx(CardContent, { className: "space-y-3", children: jsxRuntimeExports.jsxs("div", { className: "rounded-md border bg-muted/40 p-3 space-y-1", children: [jsxRuntimeExports.jsx("div", { className: "text-xs text-muted-foreground", children: t("connectors.localPathLabel") }), jsxRuntimeExports.jsx("div", { className: "font-mono text-xs break-all", children: data.media_dir || "data/media" })] }) })] }), jsxRuntimeExports.jsxs(Card, { className: "lg:col-span-8", children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsxs("div", { className: "flex flex-wrap items-center justify-between gap-2", children: [jsxRuntimeExports.jsxs(CardTitle, { className: "text-base flex items-center gap-2", children: [jsxRuntimeExports.jsx(Database, { className: "h-4 w-4 text-primary" }), " ", t("connectors.crateCardTitle")] }), jsxRuntimeExports.jsx(Badge, { variant: data.active_backend === "crate" ? "success" : "secondary", children: data.active_backend === "crate"
                                                    ? t("connectors.connectedBadge")
                                                    : form.enabled
                                                        ? t("connectors.activeBadge")
                                                        : t("connectors.disabledBadge") })] }), jsxRuntimeExports.jsx(CardDescription, { children: t("connectors.crateCardDesc") })] }), jsxRuntimeExports.jsx(CardContent, { children: jsxRuntimeExports.jsxs("form", { onSubmit: handleSaveConnector, className: "space-y-4", children: [jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4 rounded-lg border p-3.5 bg-muted/20", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.enableLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("connectors.enableDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: form.enabled, onCheckedChange: (v) => setForm({ ...form, enabled: v }) })] }), jsxRuntimeExports.jsxs("div", { className: "grid gap-4 sm:grid-cols-2", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.baseUrlLabel") }), jsxRuntimeExports.jsx(Input, { placeholder: "http://127.0.0.1:8788", value: form.base_url, onChange: (e) => setForm({ ...form, base_url: e.target.value }), required: form.enabled })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.bucketLabel") }), jsxRuntimeExports.jsx(Input, { placeholder: "reed-media", value: form.bucket, onChange: (e) => setForm({ ...form, bucket: e.target.value }), required: form.enabled })] })] }), jsxRuntimeExports.jsxs("div", { className: "grid gap-4 sm:grid-cols-2", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.tokenLabel") }), jsxRuntimeExports.jsx(Input, { type: "password", placeholder: form.has_token && !clearToken
                                                                ? t("connectors.tokenPlaceholderSet")
                                                                : t("connectors.tokenPlaceholderEmpty"), value: tokenInput, onChange: (e) => {
                                                                setTokenInput(e.target.value);
                                                                if (e.target.value)
                                                                    setClearToken(false);
                                                            } }), form.has_token && !clearToken && (jsxRuntimeExports.jsx("p", { className: "text-[11px] text-muted-foreground", children: t("connectors.tokenSetHint", { hint: form.token_hint || "****" }) })), form.has_token && (jsxRuntimeExports.jsxs("label", { className: "flex items-center gap-2 text-xs text-muted-foreground cursor-pointer pt-0.5", children: [jsxRuntimeExports.jsx(Checkbox, { checked: clearToken, onCheckedChange: (v) => setClearToken(Boolean(v)) }), jsxRuntimeExports.jsx("span", { children: t("connectors.clearTokenLabel") })] }))] }), jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.prefixLabel") }), jsxRuntimeExports.jsx(Input, { placeholder: t("connectors.prefixPlaceholder"), value: form.prefix, onChange: (e) => setForm({ ...form, prefix: e.target.value }) })] })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-2", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.mediaTypesLabel") }), jsxRuntimeExports.jsx("div", { className: "flex flex-wrap gap-4 pt-1", children: mediaTypeOptions.map((mt) => (jsxRuntimeExports.jsxs("label", { className: "flex items-center gap-2 text-xs cursor-pointer", children: [jsxRuntimeExports.jsx(Checkbox, { checked: form.media_types.includes(mt), onCheckedChange: (v) => toggleMediaType(mt, Boolean(v)) }), jsxRuntimeExports.jsx("span", { className: "uppercase font-medium", children: mt })] }, mt))) })] }), jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4 pt-1", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("connectors.fallbackLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("connectors.fallbackDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: form.fallback_local, onCheckedChange: (v) => setForm({ ...form, fallback_local: v }) })] }), testResult && (jsxRuntimeExports.jsxs("div", { className: testResult.ok
                                                ? "rounded-lg border border-emerald-500/40 bg-emerald-500/10 p-3 text-xs space-y-1"
                                                : "rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-xs space-y-1", children: [jsxRuntimeExports.jsxs("div", { className: "flex items-center gap-2 font-medium", children: [testResult.ok ? (jsxRuntimeExports.jsx(CircleCheck, { className: "h-4 w-4 text-emerald-600 dark:text-emerald-400 shrink-0" })) : (jsxRuntimeExports.jsx(CircleX, { className: "h-4 w-4 text-destructive shrink-0" })), jsxRuntimeExports.jsx("span", { children: testResult.message })] }), testResult.buckets && testResult.buckets.length > 0 && (jsxRuntimeExports.jsxs("div", { className: "text-muted-foreground", children: [t("connectors.availableBuckets"), ":", " ", jsxRuntimeExports.jsx("span", { className: "font-mono", children: testResult.buckets.join(", ") })] }))] })), jsxRuntimeExports.jsxs("div", { className: "flex flex-wrap items-center gap-2 pt-2", children: [jsxRuntimeExports.jsxs(Button, { type: "button", variant: "outline", disabled: testing, onClick: handleTest, children: [jsxRuntimeExports.jsx(Wifi, { className: "h-4 w-4" }), testing ? t("connectors.testing") : t("connectors.testBtn")] }), jsxRuntimeExports.jsxs(Button, { type: "submit", disabled: saving, children: [jsxRuntimeExports.jsx(Plug, { className: "h-4 w-4" }), saving ? t("connectors.saving") : t("connectors.saveBtn")] })] })] }) })] })] }), jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsxs(CardTitle, { className: "text-base flex items-center gap-2", children: [jsxRuntimeExports.jsx(Sparkles, { className: "h-4 w-4 text-primary" }), " ", t("connectors.aiTitle")] }), jsxRuntimeExports.jsx(CardDescription, { children: t("connectors.aiDesc") })] }), jsxRuntimeExports.jsxs(CardContent, { className: "grid gap-4 md:grid-cols-2", children: [jsxRuntimeExports.jsxs("div", { className: "rounded-lg border p-3.5 space-y-1.5", children: [jsxRuntimeExports.jsx("div", { className: "text-sm font-medium", children: t("connectors.aiReedPointTitle") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground leading-relaxed", children: t("connectors.aiReedPointDesc") })] }), jsxRuntimeExports.jsxs("div", { className: "rounded-lg border p-3.5 space-y-1.5", children: [jsxRuntimeExports.jsx("div", { className: "text-sm font-medium", children: t("connectors.aiCratePointTitle") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground leading-relaxed", children: t("connectors.aiCratePointDesc") })] })] })] })] }));
}

export { ConnectorsPage };
