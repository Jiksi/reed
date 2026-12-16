import { c as createLucideIcon, u as useLanguage, r as reactExports, ag as translate, i as api, t as toast, j as jsxRuntimeExports, d as ShieldCheck, X as Input, B as Button, g as Badge, a6 as X, ah as Textarea, b as RefreshCw } from './index-Dp1C7aCN.js';
import { C as Card, a as CardHeader, b as CardTitle, d as CardDescription, c as CardContent } from './card-BHPJBKfG.js';
import { D as Dialog, a as DialogContent, b as DialogHeader, c as DialogTitle, d as DialogDescription, e as DialogFooter } from './dialog-CFbx7FbH.js';
import { L as Label } from './label-B2CV3iI9.js';
import { S as Switch } from './switch-C9BK6BFT.js';
import { P as Plus } from './plus-BCcEyWWx.js';
import { S as Save, T as TriangleAlert } from './triangle-alert-C8j4BY3a.js';
import { R as RotateCcw } from './rotate-ccw-D4XwVEOR.js';
import { T as Trash2 } from './trash-2-DB4m8fLE.js';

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
      d: "M14 2v6a2 2 0 0 0 .245.96l5.51 10.08A2 2 0 0 1 18 22H6a2 2 0 0 1-1.755-2.96l5.51-10.08A2 2 0 0 0 10 8V2",
      key: "18mbvz"
    }
  ],
  ["path", { d: "M6.453 15h11.094", key: "3shlmq" }],
  ["path", { d: "M8.5 2h7", key: "csnxdl" }]
];
const FlaskConical = createLucideIcon("FlaskConical", __iconNode);

function PrivacyPage() {
    const { language, t } = useLanguage();
    const [settings, setSettings] = reactExports.useState(null);
    const [newKeyword, setNewKeyword] = reactExports.useState("");
    const [saving, setSaving] = reactExports.useState(false);
    const [resetBusy, setResetBusy] = reactExports.useState(null);
    const [factoryDialogOpen, setFactoryDialogOpen] = reactExports.useState(false);
    const [confirmText, setConfirmText] = reactExports.useState("");
    const [sampleText, setSampleText] = reactExports.useState(() => translate(language, "privacy.defaultSampleText"));
    const [testResult, setTestResult] = reactExports.useState(null);
    reactExports.useEffect(() => {
        const idSample = translate("id", "privacy.defaultSampleText");
        const enSample = translate("en", "privacy.defaultSampleText");
        setSampleText((prev) => {
            if (prev === idSample || prev === enSample) {
                return translate(language, "privacy.defaultSampleText");
            }
            return prev;
        });
    }, [language]);
    reactExports.useEffect(() => {
        api
            .getSettings()
            .then(setSettings)
            .catch((err) => toast.error(err.message));
    }, []);
    const runTester = async (cfg) => {
        const s = cfg || settings;
        try {
            const res = await api.testRedaction({
                sample: sampleText,
                ...(s
                    ? {
                        card_numbers: s.redact_card_numbers,
                        otp: s.redact_otp,
                        keywords: s.redact_keywords,
                        max_text_len: s.max_text_len,
                    }
                    : {}),
            });
            setTestResult(res);
        }
        catch (err) {
            toast.error(err.message);
        }
    };
    reactExports.useEffect(() => {
        if (settings) {
            runTester(settings);
        }
    }, [settings, sampleText]);
    const handleSave = async (e) => {
        e.preventDefault();
        if (!settings)
            return;
        setSaving(true);
        try {
            const updated = await api.updateSettings(settings);
            setSettings(updated);
            toast.success(t("privacy.savedToast"));
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setSaving(false);
        }
    };
    const addKeyword = () => {
        if (!settings)
            return;
        const kw = newKeyword.trim();
        if (!kw)
            return;
        if (settings.redact_keywords.some((k) => k.toLowerCase() === kw.toLowerCase())) {
            setNewKeyword("");
            return;
        }
        setSettings({ ...settings, redact_keywords: [...settings.redact_keywords, kw] });
        setNewKeyword("");
    };
    const handleResetSession = async () => {
        if (!confirm(t("privacy.resetSessionConfirm"))) {
            return;
        }
        setResetBusy("session");
        try {
            await api.resetSession();
            toast.success(t("privacy.resetSessionSuccess"));
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setResetBusy(null);
        }
    };
    const handleSwitchAccount = async () => {
        if (!confirm(t("privacy.switchAccountConfirm"))) {
            return;
        }
        setResetBusy("account");
        try {
            await api.resetAccount();
            toast.success(t("privacy.switchAccountSuccess"));
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setResetBusy(null);
        }
    };
    const handleFactoryReset = async (e) => {
        e.preventDefault();
        if (confirmText.trim() !== "RESET") {
            toast.error(t("privacy.typeResetError"));
            return;
        }
        setResetBusy("all");
        try {
            await api.resetAll("RESET");
            const fresh = await api.getSettings();
            setSettings(fresh);
            setFactoryDialogOpen(false);
            setConfirmText("");
            toast.success(t("privacy.factoryResetSuccess"));
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setResetBusy(null);
        }
    };
    if (!settings) {
        return (jsxRuntimeExports.jsx("div", { className: "py-12 text-center text-sm text-muted-foreground", children: t("privacy.loadingSettings") }));
    }
    return (jsxRuntimeExports.jsxs("div", { className: "space-y-4", children: [jsxRuntimeExports.jsxs("form", { onSubmit: handleSave, className: "grid gap-6 lg:grid-cols-2", children: [jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsxs(CardTitle, { className: "text-base flex items-center gap-2", children: [jsxRuntimeExports.jsx(ShieldCheck, { className: "h-4 w-4 text-primary" }), " ", t("privacy.redactionCardTitle")] }), jsxRuntimeExports.jsx(CardDescription, { children: t("privacy.redactionCardDesc") })] }), jsxRuntimeExports.jsxs(CardContent, { className: "space-y-5", children: [jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.redactCardLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.redactCardDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: settings.redact_card_numbers, onCheckedChange: (v) => setSettings({ ...settings, redact_card_numbers: v }) })] }), jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.redactOtpLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.redactOtpDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: settings.redact_otp, onCheckedChange: (v) => setSettings({ ...settings, redact_otp: v }) })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-2", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.keywordsLabel") }), jsxRuntimeExports.jsxs("div", { className: "flex gap-2", children: [jsxRuntimeExports.jsx(Input, { placeholder: t("privacy.keywordsPlaceholder"), value: newKeyword, onChange: (e) => setNewKeyword(e.target.value), onKeyDown: (e) => {
                                                            if (e.key === "Enter") {
                                                                e.preventDefault();
                                                                addKeyword();
                                                            }
                                                        } }), jsxRuntimeExports.jsx(Button, { type: "button", variant: "outline", className: "shrink-0", onClick: addKeyword, children: jsxRuntimeExports.jsx(Plus, { className: "h-4 w-4" }) })] }), jsxRuntimeExports.jsx("div", { className: "flex flex-wrap gap-1.5 pt-1", children: settings.redact_keywords.map((kw) => (jsxRuntimeExports.jsxs(Badge, { variant: "secondary", className: "gap-1 pr-1 break-all", children: [kw, jsxRuntimeExports.jsx("button", { type: "button", className: "rounded-full p-0.5 hover:bg-muted", onClick: () => setSettings({
                                                                ...settings,
                                                                redact_keywords: settings.redact_keywords.filter((k) => k !== kw),
                                                            }), children: jsxRuntimeExports.jsx(X, { className: "h-3 w-3" }) })] }, kw))) })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.maxTextLenLabel") }), jsxRuntimeExports.jsx(Input, { type: "number", min: 100, max: 20000, value: settings.max_text_len, onChange: (e) => setSettings({ ...settings, max_text_len: Number(e.target.value) }) })] })] })] }), jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsx(CardTitle, { className: "text-base", children: t("privacy.retentionCardTitle") }), jsxRuntimeExports.jsx(CardDescription, { children: t("privacy.retentionCardDesc") })] }), jsxRuntimeExports.jsxs(CardContent, { className: "space-y-4", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.globalRetentionLabel") }), jsxRuntimeExports.jsx(Input, { type: "number", min: 0, value: settings.max_age_days, onChange: (e) => setSettings({ ...settings, max_age_days: Number(e.target.value) }) }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.globalRetentionHint") })] }), jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4 pt-2", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.autoWhitelistLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.autoWhitelistDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: settings.auto_whitelist_group_members, onCheckedChange: (v) => setSettings({ ...settings, auto_whitelist_group_members: v }) })] }), jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4 pt-2", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.downloadMediaLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.downloadMediaDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: settings.download_media_global, onCheckedChange: (v) => setSettings({ ...settings, download_media_global: v }) })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.mediaMaxMbLabel") }), jsxRuntimeExports.jsx(Input, { type: "number", min: 1, max: 100, value: settings.media_max_mb, onChange: (e) => setSettings({ ...settings, media_max_mb: Number(e.target.value) }) })] }), jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-4 pt-2", children: [jsxRuntimeExports.jsxs("div", { className: "min-w-0", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.auditEnabledLabel") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.auditEnabledDesc") })] }), jsxRuntimeExports.jsx(Switch, { className: "shrink-0", checked: settings.audit_enabled, onCheckedChange: (v) => setSettings({ ...settings, audit_enabled: v }) })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.auditRetentionLabel") }), jsxRuntimeExports.jsx(Input, { type: "number", min: 1, value: settings.audit_retention_days, onChange: (e) => setSettings({ ...settings, audit_retention_days: Number(e.target.value) }) })] }), jsxRuntimeExports.jsx("div", { className: "pt-2", children: jsxRuntimeExports.jsxs(Button, { type: "submit", disabled: saving, className: "w-full", children: [jsxRuntimeExports.jsx(Save, { className: "h-4 w-4" }), saving ? t("privacy.saving") : t("privacy.saveAndApply")] }) })] })] })] }), jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsxs(CardTitle, { className: "text-base flex items-center gap-2", children: [jsxRuntimeExports.jsx(FlaskConical, { className: "h-4 w-4 text-primary" }), " ", t("privacy.testerTitle")] }), jsxRuntimeExports.jsx(CardDescription, { children: t("privacy.testerDesc") })] }), jsxRuntimeExports.jsxs(CardContent, { className: "grid gap-4 md:grid-cols-2", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.rawInputLabel") }), jsxRuntimeExports.jsx(Textarea, { rows: 5, value: sampleText, onChange: (e) => setSampleText(e.target.value) })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsxs("div", { className: "flex flex-wrap items-center justify-between gap-2", children: [jsxRuntimeExports.jsx(Label, { children: t("privacy.redactedOutputLabel") }), testResult?.changed && (jsxRuntimeExports.jsx(Badge, { variant: "success", children: t("privacy.sensitiveMaskedBadge") }))] }), jsxRuntimeExports.jsx("div", { className: "min-h-[116px] rounded-md border bg-muted/50 p-3 text-sm whitespace-pre-wrap break-words", children: testResult?.redacted ?? "…" })] })] })] }), jsxRuntimeExports.jsxs(Card, { id: "danger-zone", className: "border-destructive/40", children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsxs(CardTitle, { className: "text-base flex items-center gap-2 text-destructive", children: [jsxRuntimeExports.jsx(TriangleAlert, { className: "h-4 w-4" }), " ", t("privacy.dangerZoneTitle")] }), jsxRuntimeExports.jsx(CardDescription, { children: t("privacy.dangerZoneDesc") })] }), jsxRuntimeExports.jsxs(CardContent, { className: "grid gap-4 md:grid-cols-3", children: [jsxRuntimeExports.jsxs("div", { className: "rounded-lg border p-4 flex flex-col justify-between gap-3", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1", children: [jsxRuntimeExports.jsx("div", { className: "font-medium text-sm", children: t("privacy.resetSessionTitle") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.resetSessionDesc") })] }), jsxRuntimeExports.jsxs(Button, { variant: "outline", size: "sm", disabled: resetBusy !== null, onClick: handleResetSession, children: [jsxRuntimeExports.jsx(RotateCcw, { className: "h-3.5 w-3.5" }), resetBusy === "session" ? t("privacy.processing") : t("privacy.resetSessionBtn")] })] }), jsxRuntimeExports.jsxs("div", { className: "rounded-lg border border-amber-500/40 p-4 flex flex-col justify-between gap-3", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1", children: [jsxRuntimeExports.jsx("div", { className: "font-medium text-sm", children: t("privacy.switchAccountTitle") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.switchAccountDesc") })] }), jsxRuntimeExports.jsxs(Button, { variant: "outline", size: "sm", className: "border-amber-500/50 text-amber-600 dark:text-amber-400 hover:bg-amber-500/10", disabled: resetBusy !== null, onClick: handleSwitchAccount, children: [jsxRuntimeExports.jsx(RefreshCw, { className: "h-3.5 w-3.5" }), resetBusy === "account" ? t("privacy.cleaning") : t("privacy.switchAccountBtn")] })] }), jsxRuntimeExports.jsxs("div", { className: "rounded-lg border border-destructive/40 bg-destructive/5 p-4 flex flex-col justify-between gap-3", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1", children: [jsxRuntimeExports.jsx("div", { className: "font-medium text-sm text-destructive", children: t("privacy.factoryResetTitle") }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t("privacy.factoryResetDesc") })] }), jsxRuntimeExports.jsxs(Button, { variant: "destructive", size: "sm", disabled: resetBusy !== null, onClick: () => setFactoryDialogOpen(true), children: [jsxRuntimeExports.jsx(Trash2, { className: "h-3.5 w-3.5" }), " ", t("privacy.factoryResetBtn")] })] })] })] }), jsxRuntimeExports.jsx(Dialog, { open: factoryDialogOpen, onOpenChange: setFactoryDialogOpen, children: jsxRuntimeExports.jsxs(DialogContent, { children: [jsxRuntimeExports.jsxs(DialogHeader, { children: [jsxRuntimeExports.jsx(DialogTitle, { className: "text-destructive", children: t("privacy.factoryDialogTitle") }), jsxRuntimeExports.jsx(DialogDescription, { children: t("privacy.factoryDialogDesc") })] }), jsxRuntimeExports.jsxs("form", { onSubmit: handleFactoryReset, className: "space-y-4", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsxs(Label, { children: [t("privacy.typeResetBefore"), jsxRuntimeExports.jsx("code", { children: "RESET" }), t("privacy.typeResetAfter")] }), jsxRuntimeExports.jsx(Input, { placeholder: "RESET", value: confirmText, onChange: (e) => setConfirmText(e.target.value), required: true })] }), jsxRuntimeExports.jsxs(DialogFooter, { children: [jsxRuntimeExports.jsx(Button, { type: "button", variant: "outline", onClick: () => setFactoryDialogOpen(false), children: t("common.cancel") }), jsxRuntimeExports.jsx(Button, { type: "submit", variant: "destructive", disabled: resetBusy !== null, children: resetBusy === "all" ? t("privacy.deleting") : t("privacy.deleteAllPermanent") })] })] })] }) })] }));
}

export { PrivacyPage };
