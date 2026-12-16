import { u as useLanguage, r as reactExports, j as jsxRuntimeExports, B as Button, b as RefreshCw, f as formatNumber, g as Badge, X as Input, ai as Activity, h as formatUnixDate, i as api, t as toast } from './index-Dp1C7aCN.js';
import { C as Card, a as CardHeader, b as CardTitle, c as CardContent, d as CardDescription } from './card-BHPJBKfG.js';
import { R as ResponsiveContainer, X as XAxis, Y as YAxis, T as Tooltip, B as Bar } from './generateCategoricalChart-BDoOz338.js';
import { B as BarChart } from './BarChart-CtYV_N-t.js';
import { C as CartesianGrid } from './CartesianGrid-CC-a5gFZ.js';
import { S as Search } from './search-DIMgDEsn.js';

function AuditPage() {
    const { language, t } = useLanguage();
    const [entries, setEntries] = reactExports.useState([]);
    const [total, setTotal] = reactExports.useState(0);
    const [summary, setSummary] = reactExports.useState(null);
    const [tokenFilter, setTokenFilter] = reactExports.useState("");
    const [endpointFilter, setEndpointFilter] = reactExports.useState("");
    const [offset, setOffset] = reactExports.useState(0);
    const [loading, setLoading] = reactExports.useState(true);
    const limit = 40;
    const load = async (nextOffset = offset) => {
        setLoading(true);
        try {
            const res = await api.audit({
                token: tokenFilter.trim() || undefined,
                endpoint: endpointFilter.trim() || undefined,
                limit,
                offset: nextOffset,
            });
            setEntries(res.entries);
            setTotal(res.total);
            setSummary(res.summary);
        }
        catch (err) {
            toast.error(err.message);
        }
        finally {
            setLoading(false);
        }
    };
    reactExports.useEffect(() => {
        load(0);
    }, []);
    const handleFilter = (e) => {
        e.preventDefault();
        setOffset(0);
        load(0);
    };
    return (jsxRuntimeExports.jsxs("div", { className: "space-y-4", children: [jsxRuntimeExports.jsx("div", { className: "flex items-center justify-end", children: jsxRuntimeExports.jsxs(Button, { variant: "outline", size: "sm", onClick: () => load(offset), disabled: loading, children: [jsxRuntimeExports.jsx(RefreshCw, { className: `h-3.5 w-3.5 ${loading ? "animate-spin" : ""}` }), " ", t("common.refresh")] }) }), jsxRuntimeExports.jsxs("div", { className: "grid gap-6 lg:grid-cols-12", children: [jsxRuntimeExports.jsxs(Card, { className: "lg:col-span-8", children: [jsxRuntimeExports.jsx(CardHeader, { children: jsxRuntimeExports.jsx(CardTitle, { className: "text-base", children: t("audit.dailyVolumeTitle") }) }), jsxRuntimeExports.jsx(CardContent, { className: "h-56", children: summary && summary.daily.length > 0 ? (jsxRuntimeExports.jsx(ResponsiveContainer, { width: "100%", height: "100%", children: jsxRuntimeExports.jsxs(BarChart, { data: summary.daily, children: [jsxRuntimeExports.jsx(CartesianGrid, { strokeDasharray: "3 3", className: "stroke-border" }), jsxRuntimeExports.jsx(XAxis, { dataKey: "date", tick: { fontSize: 11 } }), jsxRuntimeExports.jsx(YAxis, { allowDecimals: false, tick: { fontSize: 11 } }), jsxRuntimeExports.jsx(Tooltip, { contentStyle: {
                                                    backgroundColor: "hsl(var(--card))",
                                                    borderColor: "hsl(var(--border))",
                                                    borderRadius: "8px",
                                                } }), jsxRuntimeExports.jsx(Bar, { dataKey: "count", fill: "hsl(var(--primary))", radius: [4, 4, 0, 0] })] }) })) : (jsxRuntimeExports.jsx("div", { className: "flex h-full items-center justify-center text-sm text-muted-foreground", children: t("audit.noActivityData") })) })] }), jsxRuntimeExports.jsxs(Card, { className: "lg:col-span-4", children: [jsxRuntimeExports.jsxs(CardHeader, { children: [jsxRuntimeExports.jsx(CardTitle, { className: "text-base", children: t("audit.topEndpointsTitle") }), jsxRuntimeExports.jsx(CardDescription, { children: t("audit.last24hTotal", {
                                            count: formatNumber(summary?.last_24h ?? 0, language),
                                        }) })] }), jsxRuntimeExports.jsx(CardContent, { className: "space-y-2", children: summary?.top_endpoints.length ? (summary.top_endpoints.map((ep) => (jsxRuntimeExports.jsxs("div", { className: "flex items-center justify-between gap-2 text-xs border-b pb-1.5 min-w-0", children: [jsxRuntimeExports.jsx("span", { className: "font-mono truncate", children: ep.endpoint }), jsxRuntimeExports.jsx(Badge, { variant: "secondary", className: "shrink-0", children: formatNumber(ep.count, language) })] }, ep.endpoint)))) : (jsxRuntimeExports.jsx("div", { className: "text-xs text-muted-foreground", children: t("audit.noRecords") })) })] })] }), jsxRuntimeExports.jsxs(Card, { children: [jsxRuntimeExports.jsx(CardHeader, { children: jsxRuntimeExports.jsxs("form", { onSubmit: handleFilter, className: "flex flex-col gap-2 sm:flex-row sm:items-center", children: [jsxRuntimeExports.jsxs("div", { className: "relative flex-1", children: [jsxRuntimeExports.jsx(Search, { className: "absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" }), jsxRuntimeExports.jsx(Input, { placeholder: t("audit.endpointFilterPlaceholder"), value: endpointFilter, onChange: (e) => setEndpointFilter(e.target.value), className: "pl-8" })] }), jsxRuntimeExports.jsx(Input, { placeholder: t("audit.tokenFilterPlaceholder"), value: tokenFilter, onChange: (e) => setTokenFilter(e.target.value), className: "sm:w-52" }), jsxRuntimeExports.jsx(Button, { type: "submit", size: "sm", className: "w-full sm:w-auto", children: t("common.filter") })] }) }), jsxRuntimeExports.jsxs(CardContent, { className: "p-0", children: [jsxRuntimeExports.jsx("div", { className: "md:hidden divide-y border-t", children: entries.length === 0 ? (jsxRuntimeExports.jsxs("div", { className: "p-8 text-center text-sm text-muted-foreground", children: [jsxRuntimeExports.jsx(Activity, { className: "h-6 w-6 mx-auto mb-2 opacity-40" }), t("audit.emptyEntries")] })) : (entries.map((entry) => (jsxRuntimeExports.jsxs("div", { className: "p-3.5 space-y-2 text-xs", children: [jsxRuntimeExports.jsxs("div", { className: "flex items-start justify-between gap-2", children: [jsxRuntimeExports.jsx("span", { className: "font-mono font-medium break-all", children: entry.endpoint }), jsxRuntimeExports.jsx(Badge, { className: "shrink-0", variant: entry.status >= 200 && entry.status < 300
                                                        ? "success"
                                                        : entry.status >= 400
                                                            ? "destructive"
                                                            : "secondary", children: entry.status })] }), jsxRuntimeExports.jsxs("div", { className: "flex flex-wrap items-center gap-x-2 gap-y-1 text-muted-foreground", children: [jsxRuntimeExports.jsx(Badge, { variant: "outline", children: entry.token }), jsxRuntimeExports.jsx("span", { children: formatUnixDate(entry.ts, language) }), jsxRuntimeExports.jsxs("span", { children: ["\u00B7 ", entry.n_results, " ", t("audit.colResults").toLowerCase()] })] }), entry.params && (jsxRuntimeExports.jsx("div", { className: "font-mono text-[11px] text-muted-foreground break-all rounded bg-muted/40 px-2 py-1", children: entry.params }))] }, entry.id)))) }), jsxRuntimeExports.jsx("div", { className: "hidden md:block overflow-x-auto", children: jsxRuntimeExports.jsxs("table", { className: "w-full text-sm", children: [jsxRuntimeExports.jsx("thead", { children: jsxRuntimeExports.jsxs("tr", { className: "border-y bg-muted/40 text-left text-xs font-medium text-muted-foreground", children: [jsxRuntimeExports.jsx("th", { className: "p-3", children: t("audit.colTime") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("audit.colToken") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("audit.colEndpoint") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("audit.colParams") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("audit.colResults") }), jsxRuntimeExports.jsx("th", { className: "p-3", children: t("audit.colStatus") })] }) }), jsxRuntimeExports.jsx("tbody", { className: "divide-y", children: entries.length === 0 ? (jsxRuntimeExports.jsx("tr", { children: jsxRuntimeExports.jsxs("td", { colSpan: 6, className: "p-8 text-center text-muted-foreground", children: [jsxRuntimeExports.jsx(Activity, { className: "h-6 w-6 mx-auto mb-2 opacity-40" }), t("audit.emptyEntries")] }) })) : (entries.map((entry) => (jsxRuntimeExports.jsxs("tr", { className: "text-xs", children: [jsxRuntimeExports.jsx("td", { className: "p-3 whitespace-nowrap text-muted-foreground", children: formatUnixDate(entry.ts, language) }), jsxRuntimeExports.jsx("td", { className: "p-3", children: jsxRuntimeExports.jsx(Badge, { variant: "outline", children: entry.token }) }), jsxRuntimeExports.jsx("td", { className: "p-3 font-mono font-medium", children: entry.endpoint }), jsxRuntimeExports.jsx("td", { className: "p-3 font-mono text-muted-foreground max-w-[280px] truncate", children: entry.params || "—" }), jsxRuntimeExports.jsx("td", { className: "p-3", children: entry.n_results }), jsxRuntimeExports.jsx("td", { className: "p-3", children: jsxRuntimeExports.jsx(Badge, { variant: entry.status >= 200 && entry.status < 300
                                                                ? "success"
                                                                : entry.status >= 400
                                                                    ? "destructive"
                                                                    : "secondary", children: entry.status }) })] }, entry.id)))) })] }) }), total > limit && (jsxRuntimeExports.jsxs("div", { className: "flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between border-t px-4 py-3 text-xs text-muted-foreground", children: [jsxRuntimeExports.jsx("span", { children: t("audit.showingRange", {
                                            start: offset + 1,
                                            end: Math.min(offset + limit, total),
                                            total: formatNumber(total, language),
                                        }) }), jsxRuntimeExports.jsxs("div", { className: "flex gap-2", children: [jsxRuntimeExports.jsx(Button, { variant: "outline", size: "sm", disabled: offset === 0, onClick: () => {
                                                    const next = Math.max(0, offset - limit);
                                                    setOffset(next);
                                                    load(next);
                                                }, children: t("common.previous") }), jsxRuntimeExports.jsx(Button, { variant: "outline", size: "sm", disabled: offset + limit >= total, onClick: () => {
                                                    const next = offset + limit;
                                                    setOffset(next);
                                                    load(next);
                                                }, children: t("common.next") })] })] }))] })] })] }));
}

export { AuditPage };
