const USAGE_SERIES = [
  { key: "input", label: "text_input", color: "--chart-input" },
  { key: "output", label: "text_output", color: "--chart-output" },
  { key: "hit", label: "label_cache_read", color: "--chart-cache" },
];

const USAGE_PERIODS = ["24h", "7d", "28d"];
const USAGE_BAR_HEIGHT = 22;
const ECHARTS_SRC = "https://cdn.jsdelivr.net/npm/echarts@6.0.0/dist/echarts.min.js";
let echartsLoading = null;
let usageChart = null;
let usageChartRows = [];
let usageChartDirty = false;

function ensureECharts() {
  if (typeof echarts !== "undefined") {
    return Promise.resolve(true);
  }
  if (echartsLoading) {
    return echartsLoading;
  }

  echartsLoading = new Promise((resolve) => {
    const tag = document.createElement("script");
    tag.src = ECHARTS_SRC;
    tag.onload = () => resolve(true);
    tag.onerror = () => {
      console.error("ensureECharts", ECHARTS_SRC);
      resolve(false);
    };
    document.head.appendChild(tag);
  });
  return echartsLoading;
}

async function fetchUsagePeriods(sessionId) {
  const url = sessionId ? `${API}/v1/session/${encodeURIComponent(sessionId)}?usage=1` : `${API}/v1/usage`;
  try {
    const response = await fetch(url);
    if (!response.ok) {
      return {};
    }
    const body = (await response.json()) || {};
    return (sessionId ? body.usage : body.periods) || {};
  } catch (err) {
    console.error("fetchUsagePeriods", err);
    return {};
  }
}

function usageRows(summary) {
  const rows = [];
  for (const model of Object.keys(summary || {})) {
    const one = summary[model] || {};
    const row = {
      model: model,
      input: Number(one.input) || 0,
      output: Number(one.output) || 0,
      write: Number(one.write) || 0,
      hit: Number(one.hit) || 0,
    };
    row.total = row.input + row.output + row.hit;
    if (row.total > 0) {
      rows.push(row);
    }
  }
  rows.sort((a, b) => b.total - a.total || a.model.localeCompare(b.model));
  return rows;
}

function usageNumber(value) {
  return Number(value || 0).toLocaleString();
}

function usageHitRate(input, hit) {
  const read = (input || 0) + (hit || 0);
  if (read <= 0) {
    return "0.00";
  }
  return ((hit / read) * 100).toFixed(2);
}

function renderUsageChart(rows) {
  const dom = $("#usage-chart");
  if (!dom || typeof echarts === "undefined") {
    return;
  }

  if (usageChart) {
    usageChart.dispose();
    usageChart = null;
  }
  if (rows.length === 0) {
    return;
  }

  const style = getComputedStyle(document.documentElement);
  const color = (name) => style.getPropertyValue(name).trim();
  const models = rows.map((row) => row.model).reverse();
  usageChart = echarts.init(dom, null, { renderer: "canvas" });
  usageChart.setOption({
    animation: false,
    grid: { left: 8, right: 24, top: 32, bottom: 8, containLabel: true },
    legend: {
      top: 0,
      left: 0,
      icon: "roundRect",
      itemWidth: 10,
      itemHeight: 10,
      textStyle: { fontSize: 11, color: color("--chart-text") },
    },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow", shadowStyle: { color: color("--chart-pointer") } },
      backgroundColor: color("--chart-tip-bg"),
      borderColor: color("--chart-tip-border"),
      textStyle: { color: color("--chart-tip-text") },
      valueFormatter: (value) => usageNumber(value),
    },
    xAxis: {
      type: "value",
      axisLabel: { fontSize: 11, color: color("--chart-muted"), formatter: (value) => compactToken(value) },
      splitLine: { lineStyle: { color: color("--chart-grid") } },
    },
    yAxis: {
      type: "category",
      data: models,
      axisLabel: {
        interval: 0,
        fontSize: 11,
        color: color("--chart-text"),
        width: 220,
        overflow: "truncate",
      },
      axisTick: { show: false },
      axisLine: { lineStyle: { color: color("--chart-axis") } },
    },
    series: USAGE_SERIES.map((one) => ({
      name: i18n(one.label),
      type: "bar",
      stack: "token",
      itemStyle: { color: color(one.color) },
      barMaxWidth: 14,
      data: rows.map((row) => row[one.key]).reverse(),
    })),
  });
}

window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
  if (usageChart) {
    renderUsageChart(usageChartRows);
  }
});

window.addEventListener("resize", () => {
  if (usageChart) {
    usageChart.resize();
  }
});

function usagePeriod(params) {
  const raw = String(params.period || "").toLowerCase();
  return USAGE_PERIODS.includes(raw) ? raw : USAGE_PERIODS[0];
}

function usageInitData(params) {
  const period = usagePeriod(params);
  const scope = params.chat || "";
  return {
    period: period,
    chatSuffix: scope ? `&chat=${encodeURIComponent(scope)}` : "",
    allHref: usageLink(period, ""),
    allSelected: scope === "" ? "1" : "0",
    totalLabel: i18n("label_total_tokens", period),
    emptyText: i18n("label_empty_usage", period),
    summary: { total: "-", input: "-", output: "-", hit: "-", models: "-" },
    sessions: [],
    rows: [],
    loaded: false,
    hasRows: false,
    chartHeight: "0px",
  };
}

async function loadUsagePage(params) {
  const period = usagePeriod(params);
  const scope = params.chat || "";
  pageApply(usageContent(period, scope));
  const sessions = await fetchUsageSessions();
  return { sessions: sessionCards(sessions, (id) => usageLink(period, id), scope) };
}

async function usageContent(period, scope) {
  const periods = await fetchUsagePeriods(scope);
  const rows = usageRows(periods[period] || {});
  const sum = { input: 0, output: 0, hit: 0, total: 0 };
  for (const row of rows) {
    sum.input += row.input;
    sum.output += row.output;
    sum.hit += row.hit;
    sum.total += row.total;
  }
  usageChartRows = rows;
  usageChartDirty = true;

  return {
    summary: {
      total: usageNumber(sum.total),
      input: usageNumber(sum.input),
      output: usageNumber(sum.output),
      hit: `${usageNumber(sum.hit)} (${usageHitRate(sum.input, sum.hit)}%)`,
      models: String(rows.length),
    },
    rows: rows.map((row) => ({
      model: row.model,
      input: usageNumber(row.input),
      output: usageNumber(row.output),
      hit: `${usageNumber(row.hit)} (${usageHitRate(row.input, row.hit)}%)`,
      total: usageNumber(row.total),
    })),
    loaded: true,
    hasRows: rows.length > 0,
    chartHeight: rows.length > 0 ? `${Math.max(224, rows.length * USAGE_BAR_HEIGHT + 72)}px` : "0px",
  };
}

async function showUsageChart() {
  if (!usageChartDirty) {
    return;
  }
  usageChartDirty = false;
  if (usageChartRows.length > 0 && (await ensureECharts())) {
    renderUsageChart(usageChartRows);
  }
}
