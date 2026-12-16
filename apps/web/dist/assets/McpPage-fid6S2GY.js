import { c as createLucideIcon, u as useLanguage, r as reactExports, j as jsxRuntimeExports, B as Button, K as KeyRound, g as Badge, h as formatUnixDate, e as formatRelativeTime, N as Check, Y as Input, i as api, t as toast } from './index-BLrtCf5t.js';
import { C as Card, a as CardHeader, b as CardTitle, d as CardDescription, c as CardContent } from './card-CaO9bg5q.js';
import { C as Checkbox } from './checkbox-CYZS1M_X.js';
import { D as Dialog, a as DialogContent, b as DialogHeader, c as DialogTitle, d as DialogDescription, e as DialogFooter } from './dialog-CoOyG1fD.js';
import { L as Label } from './label-B9EbWuM5.js';
import { T as Tabs, a as TabsList, b as TabsTrigger, c as TabsContent } from './tabs-XbpQge0p.js';
import { P as Plus } from './plus-BgE4Ms2T.js';
import { T as Trash2 } from './trash-2-Dp3csoyK.js';

/**
 * @license lucide-react v0.475.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */


const __iconNode$2 = [
  ["rect", { width: "14", height: "14", x: "8", y: "8", rx: "2", ry: "2", key: "17jyea" }],
  ["path", { d: "M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2", key: "zix9uf" }]
];
const Copy = createLucideIcon("Copy", __iconNode$2);

/**
 * @license lucide-react v0.475.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */


const __iconNode$1 = [
  ["polyline", { points: "4 17 10 11 4 5", key: "akl6gq" }],
  ["line", { x1: "12", x2: "20", y1: "19", y2: "19", key: "q2wloq" }]
];
const Terminal = createLucideIcon("Terminal", __iconNode$1);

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
      d: "M18 16.98h-5.99c-1.1 0-1.95.94-2.48 1.9A4 4 0 0 1 2 17c.01-.7.2-1.4.57-2",
      key: "q3hayz"
    }
  ],
  ["path", { d: "m6 17 3.13-5.78c.53-.97.1-2.18-.5-3.1a4 4 0 1 1 6.89-4.06", key: "1go1hn" }],
  ["path", { d: "m12 6 3.13 5.73C15.66 12.7 16.9 13 18 13a4 4 0 0 1 0 8", key: "qlwsc0" }]
];
const Webhook = createLucideIcon("Webhook", __iconNode);

const mcpTools = [
    { name: "list_chats", descKey: "mcp.toolListChats" },
    { name: "search_messages", descKey: "mcp.toolSearchMessages" },
    { name: "get_chat_messages", descKey: "mcp.toolGetChatMessages" },
    { name: "get_message_context", descKey: "mcp.toolGetMessageContext" },
    { name: "get_chat_stats", descKey: "mcp.toolGetChatStats" },
    { name: "list_shared_links", descKey: "mcp.toolListSharedLinks" },
    { name: "get_message_media", descKey: "mcp.toolGetMessageMedia" },
];
function McpPage() {
    const { language, t } = useLanguage();
    const [tokens, setTokens] = reactExports.useState([]);
    const [whitelisted, setWhitelisted] = reactExports.useState([]);
    const [loading, setLoading] = reactExports.useState(true);
    const [createOpen, setCreateOpen] = reactExports.useState(false);
    const [newName, setNewName] = reactExports.useState("");
    const [allChats, setAllChats] = reactExports.useState(true);
    const [selectedChats, setSelectedChats] = reactExports.useState([]);
    const [maxAgeDays, setMaxAgeDays] = reactExports.useState("90");
    const [creating, setCreating] = reactExports.useState(false);
    const [revealedToken, setRevealedToken] = reactExports.useState(null);
    const [copiedKey, setCopiedKey] = reactExports.useState(null);
    const load = async () => {
        try {
            const [tokRes, dirRes] = await Promise.all([
                api.tokens(),
                api.directory({ whitelisted: "true" }),
            ]);
            setTokens(tokRes.tokens);
            setWhitelisted(dirRes.entries);
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setLoading(false);
        }
    };
    reactExports.useEffect(() => {
        load();
    }, []);
    const copyText = async (key, text) => {
        try {
            await navigator.clipboard.writeText(text);
            setCopiedKey(key);
            toast.success(t("common.copied"));
            setTimeout(() => setCopiedKey(null), 2000);
        }
        catch {
            toast.error(t("common.copyError"));
        }
    };
    const handleCreate = async (e) => {
        e.preventDefault();
        if (!newName.trim())
            return;
        const chats = allChats ? ["*"] : selectedChats;
        if (chats.length === 0) {
            toast.error(t("mcp.minOneChatError"));
            return;
        }
        setCreating(true);
        try {
            const res = await api.createToken({
                name: newName.trim(),
                chats,
                max_age_days: Number(maxAgeDays) || 90,
            });
            setRevealedToken(res.token);
            setCreateOpen(false);
            setNewName("");
            setSelectedChats([]);
            setAllChats(true);
            await load();
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setCreating(false);
        }
    };
    const handleRevoke = async (name) => {
        if (!confirm(t("mcp.revokeConfirm", { name }))) {
            return;
        }
        try {
            await api.revokeToken(name);
            toast.success(t("mcp.revokeSuccess", { name }));
            load();
        }
        catch (err) {
            toast.error(err.message);
        }
    };
    const tokenPlaceholder = revealedToken || "<PASTE_YOUR_TOKEN_HERE>";
    const originUrl = window.location.origin;
    const stdioConfigJSON = JSON.stringify({
        mcpServers: {
            whatsapp: {
                command: "reed",
                args: ["mcp"],
                env: {
                    REED_URL: originUrl,
                    REED_TOKEN: tokenPlaceholder,
                },
            },
        },
    }, null, 2);
    const httpConfigJSON = JSON.stringify({
        mcpServers: {
            whatsapp: {
                url: `${originUrl}/mcp`,
                headers: {
                    Authorization: `Bearer ${tokenPlaceholder}`,
                },
            },
        },
    }, null, 2);
    return (jsxRuntimeExports.jsxs("div", { className: "space-y-4", children: [jsxRuntimeExports.jsx("div", { className: "flex items-center justify-end", children: jsxRuntimeExports.jsxs(Button, { size: "sm", className: "w-full sm:w-auto", onClick: () => setCreateOpen(true), children: [jsxRuntimeExports.jsx(Plus, { className: "h-4 w-4" }), " ", t("mcp.createTokenBtn")] }) }), jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsxs(CardTitle, { className: "text-base flex items-center gap-2", children: [jsxRuntimeExports.jsx(KeyRound, { className: "h-4 w-4 text-primary" }), " ", t("mcp.tokensCardTitle")] }), jsxRuntimeExports.jsx(CardDescription, { children: t("mcp.tokensCardDesc") })] }), jsxRuntimeExports.jsxs(CardContent, { className: "p-0", children: [jsxRuntimeExports.jsx("div", { className: "md:hidden divide-y border-t", children: loading ? (jsxRuntimeExports.jsx("div", { className: "p-6 text-center text-sm text-muted-foreground", children: t("mcp.loadingTokens") })) : tokens.length === 0 ? (jsxRuntimeExports.jsxs("div", { className: "p-6 text-center text-sm text-muted-foreground", children: [t("mcp.noTokensBefore"), jsxRuntimeExports.jsx("strong", { children: t("mcp.noTokensStrong") }), t("mcp.noTokensAfter")] })) : (tokens.map((tok) => (jsxRuntimeExports.jsxs("div", { className: "p-3.5 space-y-2.5", children: [jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-2", children: [jsxRuntimeExports.jsx("span", { className: "font-medium text-sm truncate", children: tok.name }), jsxRuntimeExports.jsxs(Button, { variant: "ghost", size: "sm", className: "h-8 px-2 text-destructive hover:text-destructive shrink-0", onClick: () => handleRevoke(tok.name), children: [jsxRuntimeExports.jsx(Trash2, { className: "h-3.5 w-3.5" }), " ", t("mcp.revokeBtn")] })] }), jsxRuntimeExports.jsx("div", { className: "flex flex-wrap gap-1", children: tok.chats.map((c) => (jsxRuntimeExports.jsx(Badge, { variant: "secondary", className: "text-xs", children: c === "*" ? t("mcp.allChatsScope") : c }, c))) }), jsxRuntimeExports.jsxs("div", { className: "flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground", children: [jsxRuntimeExports.jsxs("span", { children: [t("mcp.colMaxAge"), ": ", t("mcp.daysUnit", { days: tok.max_age_days })] }), jsxRuntimeExports.jsxs("span", { children: [t("mcp.colCreated"), ": ", formatUnixDate(tok.created_at, language)] }), jsxRuntimeExports.jsxs("span", { children: [t("mcp.colLastUsed"), ":", " ", tok.last_used_at
                                                            ? formatRelativeTime(tok.last_used_at, language)
                                                            : t("mcp.neverUsed")] })] })] }, tok.name)))) }), jsxRuntimeExports.jsx("div", { className: "hidden md:block overflow-x-auto", children: jsxRuntimeExports.jsxs("table", { className: "w-full text-sm", children: [jsxRuntimeExports.jsx("thead", { children: jsxRuntimeExports.jsxs("tr", { className: "border-y bg-muted/40 text-left text-xs font-medium text-muted-foreground", children: [jsxRuntimeExports.jsx("th", { className: "p-3", children: t("mcp.colName") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("mcp.colChatScope") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("mcp.colMaxAge") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("mcp.colCreated") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("mcp.colLastUsed") }), jsxRuntimeExports.jsx("th", { className: "p-3 text-right", children: t("mcp.colAction") })] }) }), jsxRuntimeExports.jsx("tbody", { className: "divide-y", children: loading ? (jsxRuntimeExports.jsx("tr", { children: jsxRuntimeExports.jsx("td", { colSpan: 6, className: "p-6 text-center text-muted-foreground", children: t("mcp.loadingTokens") }) })) : tokens.length === 0 ? (jsxRuntimeExports.jsx("tr", { children: jsxRuntimeExports.jsxs("td", { colSpan: 6, className: "p-6 text-center text-muted-foreground", children: [t("mcp.noTokensBefore"), jsxRuntimeExports.jsx("strong", { children: t("mcp.noTokensStrong") }), t("mcp.noTokensAfter")] }) })) : (tokens.map((tok) => (jsxRuntimeExports.jsxs("tr", { children: [jsxRuntimeExports.jsx("td", { className: "p-3 font-medium", children: tok.name }), jsxRuntimeExports.jsx("td", { className: "p-3", children: jsxRuntimeExports.jsx("div", { className: "flex flex-wrap gap-1", children: tok.chats.map((c) => (jsxRuntimeExports.jsx(Badge, { variant: "secondary", className: "text-xs", children: c === "*" ? t("mcp.allChatsScope") : c }, c))) }) }), jsxRuntimeExports.jsx("td", { className: "p-3 text-xs", children: t("mcp.daysUnit", { days: tok.max_age_days }) }), jsxRuntimeExports.jsx("td", { className: "p-3 text-xs text-muted-foreground", children: formatUnixDate(tok.created_at, language) }), jsxRuntimeExports.jsx("td", { className: "p-3 text-xs text-muted-foreground", children: tok.last_used_at
                                                            ? formatRelativeTime(tok.last_used_at, language)
                                                            : t("mcp.neverUsed") }), jsxRuntimeExports.jsx("td", { className: "p-3 text-right", children: jsxRuntimeExports.jsxs(Button, { variant: "ghost", size: "sm", className: "text-destructive hover:text-destructive", onClick: () => handleRevoke(tok.name), children: [jsxRuntimeExports.jsx(Trash2, { className: "h-3.5 w-3.5" }), " ", t("mcp.revokeBtn")] }) })] }, tok.name)))) })] }) })] })] }), jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsx(CardTitle, { className: "text-base", children: t("mcp.integrationTitle") }), jsxRuntimeExports.jsxs(CardDescription, { children: [t("mcp.integrationDescPrefix"), jsxRuntimeExports.jsx("code", { children: "stdio" }), " (", jsxRuntimeExports.jsx("code", { children: "reed mcp" }), ")", t("mcp.integrationDescMid"), jsxRuntimeExports.jsx("code", { children: "Streamable HTTP" }), " (", jsxRuntimeExports.jsxs("code", { className: "break-all", children: [originUrl, "/mcp"] }), ")."] })] }), jsxRuntimeExports.jsx(CardContent, { children: jsxRuntimeExports.jsxs(Tabs, { defaultValue: "http", children: [jsxRuntimeExports.jsxs(TabsList, { className: "grid grid-cols-2 w-full sm:inline-flex sm:w-auto", children: [jsxRuntimeExports.jsxs(TabsTrigger, { value: "http", className: "gap-1.5", children: [jsxRuntimeExports.jsx(Webhook, { className: "h-3.5 w-3.5" }), " ", t("mcp.httpTab")] }), jsxRuntimeExports.jsxs(TabsTrigger, { value: "stdio", className: "gap-1.5", children: [jsxRuntimeExports.jsx(Terminal, { className: "h-3.5 w-3.5" }), " ", t("mcp.stdioTab")] })] }), jsxRuntimeExports.jsx(TabsContent, { value: "http", className: "mt-3", children: jsxRuntimeExports.jsxs("div", { className: "relative", children: [jsxRuntimeExports.jsx("pre", { className: "rounded-lg border bg-muted/50 p-4 pt-12 sm:pt-4 sm:pr-24 text-xs overflow-x-auto font-mono", children: httpConfigJSON }), jsxRuntimeExports.jsxs(Button, { size: "sm", variant: "secondary", className: "absolute right-3 top-3 h-7 text-xs", onClick: () => copyText("http", httpConfigJSON), children: [copiedKey === "http" ? (jsxRuntimeExports.jsx(Check, { className: "h-3.5 w-3.5" })) : (jsxRuntimeExports.jsx(Copy, { className: "h-3.5 w-3.5" })), t("common.copy")] })] }) }), jsxRuntimeExports.jsx(TabsContent, { value: "stdio", className: "mt-3", children: jsxRuntimeExports.jsxs("div", { className: "relative", children: [jsxRuntimeExports.jsx("pre", { className: "rounded-lg border bg-muted/50 p-4 pt-12 sm:pt-4 sm:pr-24 text-xs overflow-x-auto font-mono", children: stdioConfigJSON }), jsxRuntimeExports.jsxs(Button, { size: "sm", variant: "secondary", className: "absolute right-3 top-3 h-7 text-xs", onClick: () => copyText("stdio", stdioConfigJSON), children: [copiedKey === "stdio" ? (jsxRuntimeExports.jsx(Check, { className: "h-3.5 w-3.5" })) : (jsxRuntimeExports.jsx(Copy, { className: "h-3.5 w-3.5" })), t("common.copy")] })] }) })] }) })] }), jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsx(CardHeader, { children: jsxRuntimeExports.jsx(CardTitle, { className: "text-base", children: t("mcp.catalogTitle") }) }), jsxRuntimeExports.jsx(CardContent, { className: "grid gap-3 sm:grid-cols-2 lg:grid-cols-3", children: mcpTools.map((tool) => (jsxRuntimeExports.jsxs("div", { className: "rounded-lg border p-3.5 space-y-1", children: [jsxRuntimeExports.jsx("div", { className: "font-mono text-xs font-semibold text-primary", children: tool.name }), jsxRuntimeExports.jsx("p", { className: "text-xs text-muted-foreground", children: t(tool.descKey) })] }, tool.name))) })] }), jsxRuntimeExports.jsx(Dialog, { open: createOpen, onOpenChange: setCreateOpen, children: jsxRuntimeExports.jsxs(DialogContent, { children: [jsxRuntimeExports.jsxs(DialogHeader, { children: [jsxRuntimeExports.jsx(DialogTitle, { children: t("mcp.createDialogTitle") }), jsxRuntimeExports.jsx(DialogDescription, { children: t("mcp.createDialogDesc") })] }), jsxRuntimeExports.jsxs("form", { onSubmit: handleCreate, className: "space-y-4", children: [jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("mcp.tokenNameLabel") }), jsxRuntimeExports.jsx(Input, { placeholder: t("mcp.tokenNamePlaceholder"), value: newName, onChange: (e) => setNewName(e.target.value), required: true })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-1.5", children: [jsxRuntimeExports.jsx(Label, { children: t("mcp.maxAgeLabel") }), jsxRuntimeExports.jsx(Input, { type: "number", min: 1, value: maxAgeDays, onChange: (e) => setMaxAgeDays(e.target.value) })] }), jsxRuntimeExports.jsxs("div", { className: "space-y-2", children: [jsxRuntimeExports.jsx(Label, { children: t("mcp.allowedScopeLabel") }), jsxRuntimeExports.jsxs("label", { className: "flex items-center gap-2 text-sm cursor-pointer", children: [jsxRuntimeExports.jsx(Checkbox, { checked: allChats, onCheckedChange: (v) => setAllChats(Boolean(v)) }), jsxRuntimeExports.jsx("span", { children: t("mcp.allWhitelistedOption") })] }), !allChats && (jsxRuntimeExports.jsx("div", { className: "max-h-40 overflow-y-auto rounded-md border p-2.5 space-y-2", children: whitelisted.length === 0 ? (jsxRuntimeExports.jsx("div", { className: "text-xs text-muted-foreground", children: t("mcp.noWhitelistedHint") })) : (whitelisted.map((c) => {
                                                const lbl = c.label || c.jid;
                                                const checked = selectedChats.includes(lbl);
                                                return (jsxRuntimeExports.jsxs("label", { className: "flex items-center gap-2 text-xs cursor-pointer", children: [jsxRuntimeExports.jsx(Checkbox, { checked: checked, onCheckedChange: (v) => {
                                                                setSelectedChats((prev) => v ? [...prev, lbl] : prev.filter((x) => x !== lbl));
                                                            } }), jsxRuntimeExports.jsx("span", { children: lbl })] }, c.jid));
                                            })) }))] }), jsxRuntimeExports.jsxs(DialogFooter, { children: [jsxRuntimeExports.jsx(Button, { type: "button", variant: "outline", onClick: () => setCreateOpen(false), children: t("common.cancel") }), jsxRuntimeExports.jsx(Button, { type: "submit", disabled: creating, children: creating ? t("mcp.creating") : t("mcp.generateToken") })] })] })] }) }), jsxRuntimeExports.jsx(Dialog, { open: revealedToken !== null, onOpenChange: (open) => !open && setRevealedToken(null), children: jsxRuntimeExports.jsxs(DialogContent, { children: [jsxRuntimeExports.jsxs(DialogHeader, { children: [jsxRuntimeExports.jsx(DialogTitle, { children: t("mcp.revealDialogTitle") }), jsxRuntimeExports.jsx(DialogDescription, { children: t("mcp.revealDialogDesc") })] }), jsxRuntimeExports.jsx("div", { className: "rounded-md border bg-muted p-3 font-mono text-xs break-all", children: revealedToken }), jsxRuntimeExports.jsx(DialogFooter, { children: jsxRuntimeExports.jsxs(Button, { onClick: () => revealedToken && copyText("raw", revealedToken), children: [jsxRuntimeExports.jsx(Copy, { className: "h-4 w-4" }), " ", t("mcp.copyRawToken")] }) })] }) })] }));
}

export { McpPage };
