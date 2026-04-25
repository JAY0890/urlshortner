// =============================================
//  Sniplink — Frontend Application
// =============================================

const API_BASE = window.location.origin;

// --- DOM Elements ---
const shortenForm = document.getElementById("shorten-form");
const urlInput = document.getElementById("url-input");
const shortenBtn = document.getElementById("shorten-btn");
const formError = document.getElementById("form-error");

const resultCard = document.getElementById("result-card");
const resultShortUrl = document.getElementById("result-short-url");
const resultOriginalUrl = document.getElementById("result-original-url");
const resultCode = document.getElementById("result-code");
const copyBtn = document.getElementById("copy-btn");

const statsForm = document.getElementById("stats-form");
const statsCodeInput = document.getElementById("stats-code-input");
const statsBtn = document.getElementById("stats-btn");
const statsError = document.getElementById("stats-error");
const statsResult = document.getElementById("stats-result");
const statClicks = document.getElementById("stat-clicks");
const statCodeVal = document.getElementById("stat-code-val");
const statOriginalUrl = document.getElementById("stat-original-url");
const deleteBtn = document.getElementById("delete-btn");

const recentTable = document.getElementById("recent-table");
const recentTbody = document.getElementById("recent-tbody");
const emptyState = document.getElementById("empty-state");

const toast = document.getElementById("toast");
const toastMessage = document.getElementById("toast-message");

// --- Local Storage ---
const STORAGE_KEY = "sniplink_recent";

function getRecentLinks() {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY)) || [];
  } catch {
    return [];
  }
}

function saveRecentLinks(links) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(links));
}

function addRecentLink(data) {
  const links = getRecentLinks();
  // Avoid duplicates
  const exists = links.find((l) => l.short_code === data.short_code);
  if (!exists) {
    links.unshift(data);
    // Keep max 20
    if (links.length > 20) links.pop();
    saveRecentLinks(links);
  }
  renderRecentLinks();
}

function removeRecentLink(code) {
  const links = getRecentLinks().filter((l) => l.short_code !== code);
  saveRecentLinks(links);
  renderRecentLinks();
}

// --- Render Recent Links Table ---
function renderRecentLinks() {
  const links = getRecentLinks();
  recentTbody.innerHTML = "";

  if (links.length === 0) {
    recentTable.classList.remove("has-data");
    emptyState.style.display = "";
    return;
  }

  recentTable.classList.add("has-data");
  emptyState.style.display = "none";

  links.forEach((link) => {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td><code>${escapeHtml(link.short_code)}</code></td>
      <td title="${escapeHtml(link.original_url)}">${escapeHtml(link.original_url)}</td>
      <td><a href="${escapeHtml(link.short_url)}" target="_blank" rel="noopener">${escapeHtml(link.short_url)}</a></td>
      <td>
        <button class="btn btn-icon" title="View stats" data-action="stats" data-code="${escapeHtml(link.short_code)}">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 20V10"/><path d="M12 20V4"/><path d="M6 20v-6"/></svg>
        </button>
        <button class="btn btn-icon" title="Delete" data-action="delete" data-code="${escapeHtml(link.short_code)}" style="margin-left:4px;">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
        </button>
      </td>
    `;
    recentTbody.appendChild(tr);
  });
}

// --- Utilities ---
function escapeHtml(str) {
  const div = document.createElement("div");
  div.textContent = str;
  return div.innerHTML;
}

function showToast(msg, duration = 3000) {
  toastMessage.textContent = msg;
  toast.hidden = false;
  // Trigger reflow for animation
  toast.offsetHeight;
  toast.classList.add("show");
  setTimeout(() => {
    toast.classList.remove("show");
    setTimeout(() => (toast.hidden = true), 300);
  }, duration);
}

function setLoading(btn, loading) {
  const text = btn.querySelector(".btn-text");
  const loader = btn.querySelector(".btn-loader");
  if (loading) {
    text.hidden = true;
    loader.hidden = false;
    btn.disabled = true;
  } else {
    text.hidden = false;
    loader.hidden = true;
    btn.disabled = false;
  }
}

function setError(el, msg) {
  el.textContent = msg;
}

function clearError(el) {
  el.textContent = "";
}

// --- Shorten URL ---
shortenForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  clearError(formError);
  resultCard.hidden = true;

  const rawUrl = urlInput.value.trim();
  if (!rawUrl) {
    setError(formError, "Please enter a URL.");
    return;
  }

  setLoading(shortenBtn, true);

  try {
    const res = await fetch(`${API_BASE}/shorten`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url: rawUrl }),
    });

    const data = await res.json();

    if (!res.ok) {
      setError(formError, data.error || "Something went wrong.");
      return;
    }

    // Show result
    resultShortUrl.href = data.short_url;
    resultShortUrl.textContent = data.short_url;
    resultOriginalUrl.textContent = data.original_url;
    resultCode.textContent = data.short_code;
    resultCard.hidden = false;

    // Save to recent
    addRecentLink(data);

    // Clear input
    urlInput.value = "";
    showToast("Link shortened successfully!");
  } catch (err) {
    setError(formError, "Network error — is the backend running?");
    console.error(err);
  } finally {
    setLoading(shortenBtn, false);
  }
});

// --- Copy to Clipboard ---
copyBtn.addEventListener("click", async () => {
  const url = resultShortUrl.textContent;
  try {
    await navigator.clipboard.writeText(url);
    copyBtn.classList.add("copied");
    copyBtn.querySelector("span").textContent = "Copied!";
    showToast("Copied to clipboard!");
    setTimeout(() => {
      copyBtn.classList.remove("copied");
      copyBtn.querySelector("span").textContent = "Copy";
    }, 2000);
  } catch {
    showToast("Failed to copy.");
  }
});

// --- Stats Lookup ---
statsForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  clearError(statsError);
  statsResult.hidden = true;

  const code = statsCodeInput.value.trim();
  if (!code) {
    setError(statsError, "Please enter a short code.");
    return;
  }

  setLoading(statsBtn, true);

  try {
    const res = await fetch(`${API_BASE}/stats/${code}`);
    const data = await res.json();

    if (!res.ok) {
      setError(statsError, data.error || "Not found.");
      return;
    }

    statClicks.textContent = data.clicks.toLocaleString();
    statCodeVal.textContent = data.short_code;
    statOriginalUrl.href = data.original_url;
    statOriginalUrl.textContent = data.original_url;
    statsResult.hidden = false;

    // Animate click count
    animateValue(statClicks, 0, data.clicks, 600);
  } catch (err) {
    setError(statsError, "Network error — is the backend running?");
    console.error(err);
  } finally {
    setLoading(statsBtn, false);
  }
});

// --- Animate counter ---
function animateValue(el, start, end, duration) {
  if (end === 0) {
    el.textContent = "0";
    return;
  }
  const range = end - start;
  const startTime = performance.now();

  function step(currentTime) {
    const elapsed = currentTime - startTime;
    const progress = Math.min(elapsed / duration, 1);
    const eased = 1 - Math.pow(1 - progress, 3); // ease-out cubic
    const current = Math.round(start + range * eased);
    el.textContent = current.toLocaleString();
    if (progress < 1) {
      requestAnimationFrame(step);
    }
  }
  requestAnimationFrame(step);
}

// --- Delete from Stats ---
deleteBtn.addEventListener("click", async () => {
  const code = statCodeVal.textContent;
  if (!code || code === "—") return;

  if (!confirm(`Delete short link "${code}"? This cannot be undone.`)) return;

  try {
    const res = await fetch(`${API_BASE}/redir/${code}`, { method: "DELETE" });

    if (!res.ok) {
      const data = await res.json();
      showToast(data.error || "Failed to delete.");
      return;
    }

    statsResult.hidden = true;
    statsCodeInput.value = "";
    removeRecentLink(code);
    showToast(`Link "${code}" deleted.`);
  } catch (err) {
    showToast("Network error.");
    console.error(err);
  }
});

// --- Table row actions (event delegation) ---
recentTbody.addEventListener("click", async (e) => {
  const btn = e.target.closest("[data-action]");
  if (!btn) return;

  const action = btn.dataset.action;
  const code = btn.dataset.code;

  if (action === "stats") {
    statsCodeInput.value = code;
    statsForm.dispatchEvent(new Event("submit"));
    document.getElementById("stats-section").scrollIntoView({ behavior: "smooth" });
  }

  if (action === "delete") {
    if (!confirm(`Delete "${code}"?`)) return;
    try {
      const res = await fetch(`${API_BASE}/redir/${code}`, { method: "DELETE" });
      if (res.ok) {
        removeRecentLink(code);
        showToast(`Link "${code}" deleted.`);
      } else {
        const data = await res.json();
        showToast(data.error || "Failed to delete.");
      }
    } catch {
      showToast("Network error.");
    }
  }
});

// --- Init ---
renderRecentLinks();
