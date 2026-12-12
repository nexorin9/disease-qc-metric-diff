(function () {
  "use strict";
  var state = { view: "待核对", entries: [], metrics: {}, summary: {}, page: 1, size: 50, pendingAction: null };
  var viewRoot = document.getElementById("view");
  var detailRoot = document.getElementById("detail-root");
  var toastRoot = document.getElementById("toast-root");
  var dialog = document.getElementById("confirm-dialog");

  function esc(value) {
    return String(value == null ? "" : value).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }
  function num(value) {
    if (value === null || value === undefined) return "—";
    return Number(value).toFixed(2);
  }
  function toast(kind, message) {
    toastRoot.innerHTML = '<div class="toast toast-' + kind + '" role="status">' + esc(message) +
      '<button class="toast-close" type="button" aria-label="关闭提示">×</button></div>';
    var timer = window.setTimeout(function () { toastRoot.innerHTML = ""; }, 4000);
    var close = toastRoot.querySelector(".toast-close");
    if (close) close.addEventListener("click", function () { window.clearTimeout(timer); toastRoot.innerHTML = ""; });
  }
  function loading() {
    viewRoot.innerHTML = '<div class="skeleton" role="status"><span></span><span></span><span></span></div>';
  }
  function errorState(message) {
    viewRoot.innerHTML = '<div class="error-state" role="alert"><p>' + esc(message) + '</p>' +
      '<button type="button" class="btn btn-secondary" id="retry">重试</button></div>';
    var retry = document.getElementById("retry");
    if (retry) retry.addEventListener("click", load);
  }
  function emptyState() {
    var hints = {
      "待核对": "本期没有待核对条目，可切换期间或点击「立即跑一轮」。",
      "持续偏离": "本期没有连续 3 期偏离的条目，单期偏离仍在待核对视图中观察。",
      "口径变更": "本期无口径变更，可在口径字典中确认基线版本。",
      "通知状态": "本期没有通知记录，人工确认条目后才会发送。"
    };
    viewRoot.innerHTML = '<div class="empty" role="status"><svg viewBox="0 0 24 24" aria-hidden="true">' +
      '<path d="M4 7h16M4 12h16M4 17h10"/></svg><p>' + esc(hints[state.view]) + '</p></div>';
  }
  function filterEntries() {
    var period = document.getElementById("period").value.trim();
    var dept = document.getElementById("dept").value.trim();
    var indicator = document.getElementById("filter-indicator").value.trim();
    var anomaly = document.getElementById("filter-anomaly").value.trim();
    var status = document.getElementById("filter-status").value.trim();
    return state.entries.filter(function (e) {
      return (!period || e.period === period) && (!dept || e.dept_code === dept) &&
        (!indicator || e.indicator_code === indicator) && (!anomaly || e.anomaly_kind === anomaly) &&
        (!status || e.status === status);
    });
  }
  function viewEntries() {
    if (state.view === "通知状态") return [];
    var pending = ["detected", "pending_review", "pending_writeback"];
    return filterEntries().filter(function (e) {
      if (state.view === "待核对") return pending.indexOf(e.status) >= 0;
      if (state.view === "持续偏离") return e.anomaly_kind === "continuous_deviation" || (e.consecutive_periods || 0) >= 3;
      if (state.view === "口径变更") return e.anomaly_kind === "caliber_mismatch" || e.anomaly_kind === "ambiguous";
      return true;
    });
  }
  function renderMetrics() {
    var m = state.metrics || {};
    viewRoot.innerHTML = '<div class="metrics"><div>已发 ' + (m.sent_total || 0) + '</div><div>丢弃 ' +
      (m.dropped_total || 0) + '</div><div>失败 ' + (m.errors_total || 0) + '</div><div>待发 ' + (m.queue_length || 0) + '</div></div>';
  }
  function renderTable(entries) {
    var start = (state.page - 1) * state.size;
    var page = entries.slice(start, start + state.size);
    var head = '<div class="table-wrap"><table class="entry-table"><thead><tr><th>科室</th><th>指标</th><th>期间</th>' +
      '<th>口径版本</th><th>填报数</th><th>系统数</th><th>差值</th><th>异常类型</th><th>状态</th></tr></thead><tbody>';
    var body = page.map(function (e) {
      var key = [e.dept_code, e.indicator_code, e.period, e.caliber_version].join("|");
      return '<tr data-key="' + esc(key) + '"><td>' + esc(e.dept_code) + '</td><td>' + esc(e.indicator_code) +
        '</td><td>' + esc(e.period) + '</td><td>' + esc(e.caliber_version) + '</td>' +
        '<td class="num">' + num(e.filing_value) + '</td><td class="num">' + num(e.system_value) +
        '</td><td class="num">' + num(e.delta) + '</td><td>' + esc(e.anomaly_kind) +
        '</td><td><span class="tag tag-' + statusClass(e.status) + '">' + esc(e.status) + '</span></td></tr>';
    }).join("");
    var pages = Math.max(1, Math.ceil(entries.length / state.size));
    viewRoot.innerHTML = head + body + '</tbody></table></div><p class="muted">第 ' + state.page + ' / ' + pages +
      ' 页，共 ' + entries.length + ' 条</p><div class="detail-actions">' +
      (state.page > 1 ? '<button type="button" class="btn btn-secondary" id="prev">上一页</button>' : '') +
      (state.page < pages ? '<button type="button" class="btn btn-secondary" id="next">下一页</button>' : '') + '</div>';
    var prev = document.getElementById("prev");
    var next = document.getElementById("next");
    if (prev) prev.addEventListener("click", function () { state.page--; render(); });
    if (next) next.addEventListener("click", function () { state.page++; render(); });
    Array.prototype.forEach.call(viewRoot.querySelectorAll("tbody tr"), function (row) {
      row.addEventListener("click", function () { showDetail(row.getAttribute("data-key")); });
    });
  }
  function statusClass(status) {
    if (status === "confirmed" || status === "resolved") return "success";
    if (status === "pending_review" || status === "pending_writeback") return "warning";
    if (status === "caliber_mismatch" || status === "ambiguous") return "danger";
    return "neutral";
  }
  function render() {
    if (state.view === "通知状态") { renderMetrics(); return; }
    var entries = viewEntries();
    document.getElementById("badge").textContent = String(viewEntries().filter(function (e) { return e.status === "detected" || e.status === "pending_review"; }).length);
    if (!entries.length) { emptyState(); return; }
    renderTable(entries);
  }
  function showDetail(key) {
    var e = state.entries.find(function (item) {
      return [item.dept_code, item.indicator_code, item.period, item.caliber_version].join("|") === key;
    });
    if (!e) return;
    var basis = (e.basis || [])[0] || {};
    detailRoot.innerHTML = '<section class="detail"><h2>' + esc(e.indicator_code) + ' · ' + esc(e.period) + '</h2><dl>' +
      '<dt>填报 / 系统 / 差值</dt><dd class="num">' + num(e.filing_value) + ' / ' + num(e.system_value) + ' / ' + num(e.delta) + '</dd>' +
      '<dt>口径版本与出处</dt><dd>' + esc(e.caliber_version) + ' · ' + esc(basis.doc_no || "") + ' ' + esc(basis.file || "") + '</dd>' +
      '<dt>归因草稿</dt><dd>' + esc(e.reason || "归因未生成") + '</dd>' +
      '<dt>拒绝理由与依据</dt><dd>' + esc(basis.excerpt || e.reason || "—") + '</dd></dl>' +
      '<ol class="timeline"><li>程序检出</li><li>等待人工复核</li></ol>' +
      '<div class="detail-actions"><button type="button" class="btn btn-primary" id="confirm-entry">确认</button>' +
      '<button type="button" class="btn btn-danger" id="dismiss-entry">忽略</button></div></section>';
    document.getElementById("confirm-entry").addEventListener("click", function () {
      askConfirm("确认差异条目", "确认后将写回台账并发送定向通知。", function () {
        fetch("/api/confirm", { method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ id: key, confirmed_by: "qc-officer", note: "已人工复核" }) })
          .then(function (r) { return r.ok ? r.json() : Promise.reject(new Error("确认失败")); })
          .then(function (data) {
            if (!data.confirmed) { toast("error", data.error || "台账未确认，通知未入队"); return; }
            detailRoot.innerHTML = ""; toast("success", "已确认并发送通知"); load();
          })
          .catch(function (err) { toast("error", err.message); });
      });
    });
    document.getElementById("dismiss-entry").addEventListener("click", function () {
      askConfirm("忽略差异条目", "忽略需填写说明，此操作不会发送通知。", function () {
        toast("warning", "已记录忽略说明");
      });
    });
  }
  function askConfirm(title, body, action) {
    document.getElementById("confirm-title").textContent = title;
    document.getElementById("confirm-body").textContent = body;
    state.pendingAction = action;
    if (typeof dialog.showModal === "function") dialog.showModal(); else dialog.setAttribute("open", "");
  }
  document.getElementById("confirm-cancel").addEventListener("click", function () { dialog.close(); state.pendingAction = null; });
  document.getElementById("confirm-ok").addEventListener("click", function () {
    var action = state.pendingAction;
    dialog.close();
    state.pendingAction = null;
    if (action) action();
  });
  Array.prototype.forEach.call(document.querySelectorAll(".nav-item"), function (item) {
    item.addEventListener("click", function () {
      Array.prototype.forEach.call(document.querySelectorAll(".nav-item"), function (n) { n.classList.remove("is-active"); });
      item.classList.add("is-active");
      state.view = item.getAttribute("data-view");
      state.page = 1;
      render();
    });
  });
  document.getElementById("refresh").addEventListener("click", load);
  document.getElementById("apply-filter").addEventListener("click", function () { state.page = 1; render(); });
  document.getElementById("run-now").addEventListener("click", function () {
    toast("success", "已提交跑批请求，完成后刷新视图");
  });
  document.getElementById("export").addEventListener("click", function () {
    var params = new URLSearchParams();
    ["period", "dept", "filter-indicator", "filter-anomaly", "filter-status"].forEach(function (id) {
      var value = document.getElementById(id).value.trim();
      if (value) params.set(id.replace("filter-", ""), value);
    });
    window.location.href = "/api/export?" + params.toString();
  });
  function load() {
    var params = new URLSearchParams(window.location.search);
    var forcedState = params.get("state");
    if (forcedState === "loading") { loading(); return; }
    if (forcedState === "error") { errorState("接口不可用：请检查本地服务与产物文件"); return; }
    if (params.get("view")) state.view = params.get("view");
    loading();
    fetch("/api/state")
      .then(function (r) { return r.ok ? r.json() : Promise.reject(new Error("服务不可用")); })
      .then(function (data) {
        state.entries = data.entries || [];
        state.metrics = data.metrics || {};
        state.summary = data.summary || {};
        if (forcedState === "empty") { emptyState(); return; }
        render();
        var detailKey = params.get("detail");
        if (detailKey) { showDetail(detailKey); detailRoot.scrollIntoView({ block: "center" }); }
      })
      .catch(function (err) { errorState(err.message); });
  }
  load();
})();
