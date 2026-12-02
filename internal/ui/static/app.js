// State management
const state = {
  section: 'all', // 'all', 'unread', 'archived'
  activeTag: '',
  activeDomain: '',
  searchQuery: '',
  sort: 'newest',
  viewMode: localStorage.getItem('ld_view_mode') || 'list',
  offset: 0,
  totalCount: 0,
  bookmarks: [],
  filteredBookmarks: [],
  selected: new Set(),
  activeBookmarkId: null,
  highlightedIndex: 0,
  tags: [],
  domains: {},
  settings: {},
  notesMode: 'edit',
  tagAcMatches: [],
  tagAcIndex: 0
};

let confirmCallback = null;

// Initialization
window.addEventListener('DOMContentLoaded', async () => {
  await loadUserSettings();
  setViewMode(state.viewMode);
  registerGlobalHotkeys();
  refreshAllData();

  if (window.location.hash === '#settings-profile') {
    openSettingsModal();
    switchSettingsTab('profile', document.querySelector('.settings-tab-btn'));
  }
});

// Mobile Sidebar Drawer
function toggleMobileSidebar() {
  const sb = document.getElementById('mainSidebar');
  const bd = document.getElementById('sidebarBackdrop');
  const isOpen = sb.classList.toggle('mobile-open');
  bd.classList.toggle('open', isOpen);
}
function closeMobileSidebar() {
  document.getElementById('mainSidebar').classList.remove('mobile-open');
  document.getElementById('sidebarBackdrop').classList.remove('open');
}

// Custom Confirm Modal
function showConfirmModal(title, message, onConfirm, confirmLabel = 'Confirm') {
  document.getElementById('confirmModalTitle').textContent = title;
  document.getElementById('confirmModalMsg').textContent = message;
  document.getElementById('confirmModalBtn').textContent = confirmLabel;
  confirmCallback = onConfirm;
  document.getElementById('confirmModal').classList.add('open');
}
function closeConfirmModal(e) {
  if (!e || e.target.id === 'confirmModal') {
    document.getElementById('confirmModal').classList.remove('open');
    confirmCallback = null;
  }
}
function executeConfirmModal() {
  const cb = confirmCallback;
  closeConfirmModal();
  if (typeof cb === 'function') cb();
}

async function loadUserSettings() {
  try {
    const res = await fetch('/api/user/profile/');
    if (res.ok) {
      state.settings = await res.json();
      applySettings(state.settings);
      populateSettingsForm(state.settings);
    }
  } catch (e) {}
}

function applySettings(cfg) {
  if (!cfg) return;

  if (cfg.theme === 'light') {
    document.body.setAttribute('data-theme', 'light');
  } else if (cfg.theme === 'dark') {
    document.body.removeAttribute('data-theme');
  } else {
    if (window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches) {
      document.body.setAttribute('data-theme', 'light');
    } else {
      document.body.removeAttribute('data-theme');
    }
  }

  const customCssEl = document.getElementById('userCustomCSS');
  if (customCssEl) customCssEl.textContent = cfg.custom_css || '';

  const sidebar = document.getElementById('mainSidebar');
  if (sidebar) {
    if (cfg.collapse_side_panel) sidebar.classList.add('collapsed');
    else sidebar.classList.remove('collapsed');
  }

  renderStream();
  renderTagsSidebar();
}

function populateSettingsForm(cfg) {
  if (!cfg) return;
  const setVal = (id, v) => { const el = document.getElementById(id); if (el) el.value = v; };
  const setChk = (id, v) => { const el = document.getElementById(id); if (el) el.checked = v; };

  setVal('cfgTheme', cfg.theme || 'auto');
  setVal('cfgDateFormat', cfg.bookmark_date_display || 'relative');
  setVal('cfgDescFormat', cfg.bookmark_description || 'inline');
  setChk('cfgShowUrl', cfg.display_url !== false);
  setChk('cfgShowNotes', cfg.permanent_notes || false);
  setVal('cfgLinkTarget', cfg.bookmark_link_target || '_blank');
  setVal('cfgItemsPerPage', cfg.items_per_page || 30);
  setChk('cfgStickyPagination', cfg.sticky_pagination || false);
  setChk('cfgCollapseSidePanel', cfg.collapse_side_panel || false);
  setChk('cfgHideBundles', cfg.hide_bundles || false);
  setVal('cfgTagSearch', cfg.tag_search || 'strict');
  setChk('cfgLegacySearch', cfg.enable_legacy_search || false);
  setVal('cfgTagGrouping', cfg.tag_grouping || 'alphabetical');
  setVal('cfgAutoTagging', cfg.auto_tagging_rules || '');
  setChk('cfgFavicons', cfg.enable_favicons !== false);
  setChk('cfgPreviewImages', cfg.enable_preview_images || false);
  setVal('cfgWebArchive', cfg.web_archive_integration || 'disabled');
  setChk('cfgSharing', cfg.enable_sharing || false);
  setChk('cfgPublicSharing', cfg.enable_public_sharing || false);
  setChk('cfgDefaultUnread', cfg.default_unread || false);
  setChk('cfgDefaultShared', cfg.default_shared || false);
  setVal('cfgCustomCSS', cfg.custom_css || '');
  setVal('cfgLandingPage', cfg.landing_page || 'login');
  setVal('cfgGuestProfile', cfg.guest_profile || 'standard');
  setChk('cfgPrefetch', cfg.prefetch_on_hover || false);

  const actions = cfg.bookmark_actions || ['view', 'edit', 'archive', 'remove'];
  setChk('actView', actions.includes('view'));
  setChk('actEdit', actions.includes('edit'));
  setChk('actArchive', actions.includes('archive'));
  setChk('actRemove', actions.includes('remove'));
}

async function saveSettingsForm() {
  const actions = [];
  if (document.getElementById('actView').checked) actions.push('view');
  if (document.getElementById('actEdit').checked) actions.push('edit');
  if (document.getElementById('actArchive').checked) actions.push('archive');
  if (document.getElementById('actRemove').checked) actions.push('remove');

  const payload = {
    theme: document.getElementById('cfgTheme').value,
    bookmark_date_display: document.getElementById('cfgDateFormat').value,
    bookmark_description: document.getElementById('cfgDescFormat').value,
    bookmark_link_target: document.getElementById('cfgLinkTarget').value,
    display_url: document.getElementById('cfgShowUrl').checked,
    permanent_notes: document.getElementById('cfgShowNotes').checked,
    bookmark_actions: actions,
    items_per_page: parseInt(document.getElementById('cfgItemsPerPage').value, 10) || 30,
    sticky_pagination: document.getElementById('cfgStickyPagination').checked,
    collapse_side_panel: document.getElementById('cfgCollapseSidePanel').checked,
    hide_bundles: document.getElementById('cfgHideBundles').checked,
    tag_search: document.getElementById('cfgTagSearch').value,
    enable_legacy_search: document.getElementById('cfgLegacySearch').checked,
    tag_grouping: document.getElementById('cfgTagGrouping').value,
    auto_tagging_rules: document.getElementById('cfgAutoTagging').value,
    enable_favicons: document.getElementById('cfgFavicons').checked,
    enable_preview_images: document.getElementById('cfgPreviewImages').checked,
    web_archive_integration: document.getElementById('cfgWebArchive').value,
    enable_sharing: document.getElementById('cfgSharing').checked,
    enable_public_sharing: document.getElementById('cfgPublicSharing').checked,
    default_unread: document.getElementById('cfgDefaultUnread').checked,
    default_shared: document.getElementById('cfgDefaultShared').checked,
    custom_css: document.getElementById('cfgCustomCSS').value,
    landing_page: document.getElementById('cfgLandingPage').value,
    guest_profile: document.getElementById('cfgGuestProfile').value,
    prefetch_on_hover: document.getElementById('cfgPrefetch').checked
  };

  try {
    const res = await fetch('/api/user/profile/', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });
    if (res.ok) {
      state.settings = await res.json();
      applySettings(state.settings);
      showToast('Settings saved successfully');
      closeSettingsModal();
      fetchBookmarks();
    } else {
      showToast('Failed to save settings');
    }
  } catch (e) {
    showToast('Save error');
  }
}

async function submitPasswordChange() {
  const oldPwd = document.getElementById('pwdOld').value;
  const newPwd = document.getElementById('pwdNew').value;
  const confirmPwd = document.getElementById('pwdConfirm').value;

  if (!oldPwd || !newPwd) {
    showToast('Please fill all password fields');
    return;
  }
  if (newPwd !== confirmPwd) {
    showToast('New passwords do not match');
    return;
  }

  try {
    const res = await fetch('/api/user/change-password/', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ old_password: oldPwd, new_password: newPwd })
    });
    const data = await res.json();
    if (res.ok) {
      showToast('Password changed successfully');
      document.getElementById('pwdOld').value = '';
      document.getElementById('pwdNew').value = '';
      document.getElementById('pwdConfirm').value = '';
    } else {
      showToast(data.detail || 'Password change failed');
    }
  } catch (e) {
    showToast('Password change error');
  }
}

function regenerateToken() {
  showConfirmModal(
    'Regenerate API Token',
    'Any connected browser extension or mobile app will need to be reconfigured with the new token.',
    async () => {
      try {
        const res = await fetch('/api/user/token/regenerate/', { method: 'POST' });
        if (res.ok) {
          const data = await res.json();
          document.getElementById('apiTokenBox').value = data.api_token;
          showToast('New API Token generated');
        }
      } catch (e) {
        showToast('Failed to regenerate token');
      }
    },
    'Regenerate'
  );
}

function switchSettingsTab(tabName, btnEl) {
  document.querySelectorAll('.settings-tab-btn').forEach(b => b.classList.remove('active'));
  document.querySelectorAll('.settings-tab-pane').forEach(p => p.classList.remove('active'));
  if (btnEl) btnEl.classList.add('active');
  const target = document.getElementById('tab-' + tabName);
  if (target) target.classList.add('active');
}

async function refreshAllData() {
  await Promise.all([fetchBookmarks(), fetchTags(), fetchCounts()]);
}

async function fetchCounts() {
  try {
    const res = await fetch('/api/bookmarks/counts/');
    if (!res.ok) return;
    const c = await res.json();
    document.getElementById('countAll').textContent = c.all ?? 0;
    document.getElementById('countUnread').textContent = c.unread ?? 0;
    document.getElementById('countArchived').textContent = c.archived ?? 0;
  } catch (e) {}
}

function renderSkeletons() {
  const container = document.getElementById('streamContainer');
  if (!container) return;
  container.innerHTML = Array.from({ length: 6 }, () => '<div class="skeleton-row"></div>').join('');
}

async function fetchBookmarks() {
  const limit = (state.settings && state.settings.items_per_page) ? state.settings.items_per_page : 30;
  let url = '/api/bookmarks/?limit=' + encodeURIComponent(limit) + '&offset=' + encodeURIComponent(state.offset);
  if (state.section === 'unread') url += '&unread=yes';
  if (state.section === 'archived') url += '&is_archived=yes';
  if (state.searchQuery) url += '&q=' + encodeURIComponent(state.searchQuery);

  if (state.bookmarks.length === 0) {
    renderSkeletons();
  }

  try {
    const res = await fetch(url);
    if (!res.ok) throw new Error('Fetch failed');
    const data = await res.json();
    state.bookmarks = data.results || [];
    state.totalCount = data.count || 0;
    calculateDomainStats();
    renderStream();
    renderPagination(limit);
  } catch (e) {
    showToast('Failed to load bookmarks');
  }
}

function renderPagination(limit) {
  const bar = document.getElementById('paginationBar');
  if (!bar) return;
  if (state.totalCount <= limit) {
    bar.style.display = 'none';
    return;
  }
  bar.style.display = 'flex';
  if (state.settings && state.settings.sticky_pagination) {
    bar.style.position = 'sticky';
    bar.style.bottom = '1rem';
    bar.style.zIndex = '20';
  } else {
    bar.style.position = '';
    bar.style.bottom = '';
    bar.style.zIndex = '';
  }
  const currentPage = Math.floor(state.offset / limit) + 1;
  const totalPages = Math.max(1, Math.ceil(state.totalCount / limit));
  document.getElementById('paginationInfo').textContent = `Page ${currentPage} of ${totalPages} (${state.totalCount} total)`;
  document.getElementById('btnPrevPage').disabled = state.offset <= 0;
  document.getElementById('btnNextPage').disabled = state.offset + limit >= state.totalCount;
}

function changePage(delta) {
  const limit = (state.settings && state.settings.items_per_page) ? state.settings.items_per_page : 30;
  const nextOffset = Math.max(0, state.offset + delta * limit);
  if (nextOffset >= state.totalCount && delta > 0) return;
  state.offset = nextOffset;
  fetchBookmarks();
  window.scrollTo({ top: 0, behavior: 'smooth' });
}

async function fetchTags() {
  try {
    const res = await fetch('/api/tags/?limit=500');
    if (!res.ok) return;
    const data = await res.json();
    state.tags = data.results || [];
    renderTagsSidebar();
  } catch (e) {}
}

function calculateDomainStats() {
  const counts = {};
  state.bookmarks.forEach(b => {
    try {
      const u = new URL(b.url);
      const host = u.hostname.replace(/^www\./, '');
      counts[host] = (counts[host] || 0) + 1;
    } catch (e) {}
  });
  state.domains = counts;
  renderDomainsSidebar();
}

function renderDomainsSidebar() {
  const container = document.getElementById('domainListContainer');
  const sorted = Object.entries(state.domains).sort((a, b) => b[1] - a[1]).slice(0, 8);
  if (sorted.length === 0) {
    container.innerHTML = '<div style="font-size:0.75rem; color:var(--text-muted); padding:0.35rem 0.65rem;">No domains yet</div>';
    return;
  }
  container.innerHTML = sorted.map(([host, count]) => {
    const isActive = state.activeDomain === host;
    const favUrl = 'https://www.google.com/s2/favicons?domain=' + encodeURIComponent(host) + '&sz=32';
    return `
      <button type="button" class="domain-row ${isActive ? 'active' : ''}" onclick="filterByDomain('${escapeHtml(host)}')">
        <div class="domain-meta">
          <img class="domain-fav" src="${favUrl}" loading="lazy" alt="" onerror="this.src='/static/favicon.ico'">
          <span class="domain-name">${escapeHtml(host)}</span>
        </div>
        <span class="badge-count">${count}</span>
      </button>
    `;
  }).join('');
}

function renderTagsSidebar() {
  const container = document.getElementById('tagListContainer');
  if (state.tags.length === 0) {
    container.innerHTML = '<div style="font-size:0.75rem; color:var(--text-muted); padding:0.35rem 0.65rem;">No tags yet</div>';
    return;
  }

  const grouping = state.settings.tag_grouping || 'alphabetical';
  if (grouping === 'alphabetical') {
    const sorted = [...state.tags].sort((a, b) => a.name.localeCompare(b.name));
    const groups = {};
    sorted.forEach(t => {
      const firstChar = (t.name[0] || '#').toUpperCase();
      if (!groups[firstChar]) groups[firstChar] = [];
      groups[firstChar].push(t);
    });

    let html = '';
    for (const [letter, tags] of Object.entries(groups)) {
      html += `<div class="tag-group-header">${escapeHtml(letter)}</div>`;
      html += tags.map(t => {
        const isActive = state.activeTag === t.name;
        const hue = Math.abs(hashCode(t.name)) % 360;
        return `
          <button type="button" class="tag-row ${isActive ? 'active' : ''}" onclick="filterByTag('${escapeHtml(t.name)}')">
            <div style="display:flex; align-items:center;">
              <span class="tag-indicator" style="background:hsl(${hue}, 80%, 65%);"></span>
              <span>#${escapeHtml(t.name)}</span>
            </div>
          </button>
        `;
      }).join('');
    }
    container.innerHTML = html;
  } else {
    container.innerHTML = state.tags.map(t => {
      const isActive = state.activeTag === t.name;
      const hue = Math.abs(hashCode(t.name)) % 360;
      return `
        <button type="button" class="tag-row ${isActive ? 'active' : ''}" onclick="filterByTag('${escapeHtml(t.name)}')">
          <div style="display:flex; align-items:center;">
            <span class="tag-indicator" style="background:hsl(${hue}, 80%, 65%);"></span>
            <span>#${escapeHtml(t.name)}</span>
          </div>
        </button>
      `;
    }).join('');
  }
}

// Stream Rendering
function renderStream() {
  const container = document.getElementById('streamContainer');
  if (!container) return;
  let filtered = [...state.bookmarks];

  if (state.activeTag) {
    filtered = filtered.filter(b => (b.tag_names || []).includes(state.activeTag));
  }
  if (state.activeDomain) {
    filtered = filtered.filter(b => {
      try {
        return new URL(b.url).hostname.replace(/^www\./, '') === state.activeDomain;
      } catch (e) { return false; }
    });
  }

  if (state.sort === 'newest') {
    filtered.sort((a, b) => new Date(b.date_added) - new Date(a.date_added));
  } else if (state.sort === 'oldest') {
    filtered.sort((a, b) => new Date(a.date_added) - new Date(b.date_added));
  } else if (state.sort === 'alpha') {
    filtered.sort((a, b) => (a.title || a.url).localeCompare(b.title || b.url));
  }

  state.filteredBookmarks = filtered;
  if (state.highlightedIndex >= filtered.length) {
    state.highlightedIndex = Math.max(0, filtered.length - 1);
  }

  if (filtered.length === 0) {
    container.innerHTML = `
      <div class="empty-canvas">
        <div class="empty-icon">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"></path></svg>
        </div>
        <h3 style="font-size:1.15rem; font-weight:700; color:var(--text);">No bookmarks found</h3>
        <p style="font-size:0.85rem; max-width:320px;">Press <kbd class="kbd-chip">N</kbd> to add a new link, or <kbd class="kbd-chip">⌘K</kbd> to open commands.</p>
      </div>
    `;
    return;
  }

  const cfg = state.settings || {};
  const target = cfg.bookmark_link_target || '_blank';
  const showFavicons = cfg.enable_favicons !== false;
  const showPreviews = cfg.enable_preview_images || false;
  const showUrl = cfg.display_url !== false;
  const permNotes = cfg.permanent_notes || false;
  const dateDisplay = cfg.bookmark_date_display || 'relative';
  const allowedActions = cfg.bookmark_actions || ['view', 'edit', 'archive', 'remove'];

  container.innerHTML = filtered.map((b, idx) => {
    const isSelected = state.selected.has(b.id);
    const isInspected = state.activeBookmarkId === b.id;
    const isFocused = idx === state.highlightedIndex;
    const host = getHostname(b.url);
    const favUrl = 'https://www.google.com/s2/favicons?domain=' + encodeURIComponent(host) + '&sz=32';
    const previewImg = b.preview_image_url ? safeUrl(b.preview_image_url) : '/static/preview-placeholder.svg';

    let dateStr = '';
    if (dateDisplay === 'relative') {
      dateStr = formatTimeAgo(b.date_added);
    } else if (dateDisplay === 'absolute') {
      dateStr = new Date(b.date_added).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
    }

    const tagsHtml = (b.tag_names || []).map(t => `<button type="button" class="tag-chip" onclick="event.stopPropagation(); filterByTag('${escapeHtml(t)}')">#${escapeHtml(t)}</button>`).join('');

    return `
      <div class="stream-row ${isSelected ? 'selected' : ''} ${isInspected ? 'active-inspected' : ''} ${isFocused ? 'keyboard-active' : ''}" id="stream-row-${idx}" data-id="${b.id}" onclick="inspectBookmark(${b.id})">
        ${showPreviews ? `
          <div class="card-preview-wrap">
            <img class="card-preview-img" src="${previewImg}" loading="lazy" alt="" onerror="this.src='/static/preview-placeholder.svg'">
          </div>
        ` : ''}
        <input type="checkbox" class="row-check" aria-label="Select bookmark" ${isSelected ? 'checked' : ''} onclick="event.stopPropagation(); toggleSelect(${b.id}, ${idx})">
        ${showFavicons ? `<img class="row-favicon" src="${favUrl}" loading="lazy" alt="" onerror="this.src='/static/favicon.ico'">` : ''}

        <div class="row-body">
          <div class="row-primary">
            ${b.unread ? '<span class="row-unread-dot" title="Read Later"></span>' : ''}
            ${b.is_archived ? '<span class="row-archived-pill">Archived</span>' : ''}
            <a class="row-title" href="${safeUrl(b.url)}" target="${target}" rel="noopener" onclick="event.stopPropagation()">${escapeHtml(b.title || b.url)}</a>
            <span class="row-host">${escapeHtml(host)}</span>
          </div>

          ${showUrl ? `<a class="row-url-line" href="${safeUrl(b.url)}" target="${target}" rel="noopener" onclick="event.stopPropagation()">${escapeHtml(b.url)}</a>` : ''}

          <div class="row-meta-line">
            ${b.description ? `<span class="row-desc-teaser">${escapeHtml(b.description)}</span>` : ''}
            <div class="row-tags-cluster">${tagsHtml}</div>
            ${dateStr ? `<span style="margin-left:auto; font-family:var(--font-mono); font-size:0.72rem;">${dateStr}</span>` : ''}
          </div>

          ${permNotes && b.notes ? `<div class="row-permanent-notes">${escapeHtml(b.notes)}</div>` : ''}
        </div>

        <div class="row-actions" onclick="event.stopPropagation()">
          ${allowedActions.includes('view') ? `
            <button type="button" class="row-action-btn" title="Inspect / Notes (Space)" aria-label="Inspect bookmark" onclick="inspectBookmark(${b.id})">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle cx="12" cy="12" r="3"></circle></svg>
            </button>
          ` : ''}
          <button type="button" class="row-action-btn" title="Copy URL" aria-label="Copy URL" onclick="copyText('${escapeHtml(b.url)}')">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path></svg>
          </button>
          <button type="button" class="row-action-btn" title="${b.unread ? 'Mark as Read' : 'Mark as Unread'}" aria-label="Toggle unread" onclick="toggleRowRead(${b.id}, ${b.unread})">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><polyline points="12 6 12 12 16 14"></polyline></svg>
          </button>
          ${allowedActions.includes('archive') ? `
            <button type="button" class="row-action-btn" title="${b.is_archived ? 'Unarchive' : 'Archive'}" aria-label="Toggle archive" onclick="toggleArchiveBookmark(${b.id})">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="21 8 21 21 3 21 3 8"></polyline><rect x="1" y="3" width="22" height="5"></rect><line x1="10" y1="12" x2="14" y2="12"></line></svg>
            </button>
          ` : ''}
          ${allowedActions.includes('edit') ? `
            <button type="button" class="row-action-btn" title="Edit" aria-label="Edit bookmark" onclick="editBookmarkDialog(${b.id})">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"></path><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"></path></svg>
            </button>
          ` : ''}
          ${allowedActions.includes('remove') ? `
            <button type="button" class="row-action-btn" title="Delete" aria-label="Delete bookmark" style="color:var(--danger);" onclick="deleteBookmarkById(${b.id})">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path></svg>
            </button>
          ` : ''}
        </div>
      </div>
    `;
  }).join('');
}

// Inspector Drawer logic & Markdown Preview
function inspectBookmark(id, preserveNotes = false) {
  const b = state.bookmarks.find(x => x.id === id);
  if (!b) return;
  state.activeBookmarkId = id;
  const host = getHostname(b.url);

  document.getElementById('inspTitle').textContent = b.title || b.url;
  document.getElementById('inspUrl').href = safeUrl(b.url);
  document.getElementById('inspUrl').querySelector('span').textContent = b.url;
  document.getElementById('inspDomain').textContent = host;
  document.getElementById('inspFavicon').src = 'https://www.google.com/s2/favicons?domain=' + encodeURIComponent(host) + '&sz=32';
  document.getElementById('inspDate').textContent = new Date(b.date_added).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
  document.getElementById('inspDescription').textContent = b.description || 'No excerpt or description available.';
  if (!preserveNotes) {
    document.getElementById('inspNotes').value = b.notes || '';
    setNotesTab('edit');
  }

  const words = ((b.title || '') + ' ' + (b.description || '')).split(/\s+/).length;
  document.getElementById('inspReadTime').textContent = Math.max(1, Math.round(words / 60)) + ' min read';
  document.getElementById('inspStatus').textContent = (b.unread ? 'Unread' : 'Read') + ' • ' + (b.is_archived ? 'Archived' : 'Active');

  document.getElementById('inspToggleReadBtn').textContent = b.unread ? 'Mark as Read' : 'Mark as Unread';
  document.getElementById('inspToggleArchiveBtn').textContent = b.is_archived ? 'Unarchive' : 'Archive';

  document.getElementById('inspectorDrawer').classList.add('open');
  renderStream();
}

function closeInspector() {
  state.activeBookmarkId = null;
  document.getElementById('inspectorDrawer').classList.remove('open');
  renderStream();
}

function setNotesTab(mode) {
  state.notesMode = mode;
  const ta = document.getElementById('inspNotes');
  const pv = document.getElementById('inspNotesPreview');
  const btnE = document.getElementById('btnNotesEdit');
  const btnP = document.getElementById('btnNotesPreview');
  if (mode === 'preview') {
    pv.innerHTML = renderSafeMarkdown(ta.value);
    ta.style.display = 'none';
    pv.style.display = 'block';
    btnP.classList.add('active');
    btnE.classList.remove('active');
  } else {
    ta.style.display = 'block';
    pv.style.display = 'none';
    btnE.classList.add('active');
    btnP.classList.remove('active');
  }
}

function renderSafeMarkdown(md) {
  if (!md || !md.trim()) return '<span style="color:var(--text-muted); font-style:italic;">No notes yet.</span>';
  let html = escapeHtml(md);
  html = html.replace(/```([\s\S]*?)```/g, '<pre><code>$1</code></pre>');
  html = html.replace(/`([^`]+)`/g, '<code>$1</code>');
  html = html.replace(/^### (.+)$/gm, '<h3>$1</h3>');
  html = html.replace(/^## (.+)$/gm, '<h2>$1</h2>');
  html = html.replace(/^# (.+)$/gm, '<h1>$1</h1>');
  html = html.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
  html = html.replace(/\*([^*]+)\*/g, '<em>$1</em>');
  html = html.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener">$1</a>');
  html = html.replace(/^- (.+)$/gm, '<li>$1</li>');
  html = html.replace(/(<li>.*<\/li>\n?)+/g, '<ul>$&</ul>');
  return html.replace(/\n/g, '<br>');
}

let notesAutoSaveTimer;
function handleNotesInput() {
  clearTimeout(notesAutoSaveTimer);
  const status = document.getElementById('notesSaveState');
  if (status) status.textContent = 'Unsaved...';
  notesAutoSaveTimer = setTimeout(() => saveInspectorNotes(true), 1200);
}

async function saveInspectorNotes(silent = false) {
  if (!state.activeBookmarkId) return;
  const notes = document.getElementById('inspNotes').value;
  try {
    const res = await fetch('/api/bookmarks/' + state.activeBookmarkId + '/', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ notes: notes })
    });
    if (res.ok) {
      const status = document.getElementById('notesSaveState');
      if (status) status.textContent = 'Saved';
      if (!silent) showToast('Notes saved');
      const b = state.bookmarks.find(x => x.id === state.activeBookmarkId);
      if (b) b.notes = notes;
    }
  } catch (e) {
    if (!silent) showToast('Failed to save notes');
  }
}

async function toggleInspRead() {
  if (!state.activeBookmarkId) return;
  const b = state.bookmarks.find(x => x.id === state.activeBookmarkId);
  if (!b) return;
  await toggleRowRead(b.id, b.unread);
  inspectBookmark(b.id, true);
}

async function toggleArchiveBookmark(id) {
  const b = state.bookmarks.find(x => x.id === id);
  if (!b) return;
  const wasArchived = b.is_archived;
  const action = wasArchived ? 'unarchive' : 'archive';
  const res = await fetch('/api/bookmarks/' + b.id + '/' + action + '/', { method: 'POST' });
  if (!res.ok) {
    showToast('Failed to update archive status');
    return;
  }
  if (state.activeBookmarkId === id) closeInspector();
  await refreshAllData();
  showToast(wasArchived ? 'Unarchived' : 'Archived', 'Undo', async () => {
    const undoAction = wasArchived ? 'archive' : 'unarchive';
    await fetch('/api/bookmarks/' + id + '/' + undoAction + '/', { method: 'POST' });
    refreshAllData();
  });
}

async function toggleInspArchive() {
  if (!state.activeBookmarkId) return;
  await toggleArchiveBookmark(state.activeBookmarkId);
}

function deleteBookmarkById(id) {
  showConfirmModal(
    'Delete Bookmark',
    'Are you sure you want to permanently delete this bookmark?',
    async () => {
      if (state.activeBookmarkId === id) closeInspector();
      const res = await fetch('/api/bookmarks/' + id + '/', { method: 'DELETE' });
      if (res.ok) {
        showToast('Bookmark deleted');
        refreshAllData();
      } else {
        showToast('Failed to delete bookmark');
      }
    },
    'Delete'
  );
}

function deleteInspBookmark() {
  if (!state.activeBookmarkId) return;
  deleteBookmarkById(state.activeBookmarkId);
}

function copyInspectorMarkdown() {
  const b = state.bookmarks.find(x => x.id === state.activeBookmarkId);
  if (!b) return;
  const md = '[' + (b.title || b.url) + '](' + b.url + ')';
  copyText(md, 'Markdown link copied');
}

function openWaybackMachine() {
  const b = state.bookmarks.find(x => x.id === state.activeBookmarkId);
  if (!b) return;
  window.open('https://web.archive.org/web/*/' + encodeURI(b.url), '_blank', 'noopener');
}

// Actions & Bulk (Incremental DOM updates)
function toggleSelect(id, idx) {
  if (state.selected.has(id)) {
    state.selected.delete(id);
  } else {
    state.selected.add(id);
  }
  syncBulkDock();
  if (typeof idx === 'number') {
    const row = document.getElementById('stream-row-' + idx);
    if (row) {
      row.classList.toggle('selected', state.selected.has(id));
      const chk = row.querySelector('.row-check');
      if (chk) chk.checked = state.selected.has(id);
      return;
    }
  }
  renderStream();
}

function clearBulkSelection() {
  state.selected.clear();
  syncBulkDock();
  document.querySelectorAll('.stream-row.selected').forEach(row => {
    row.classList.remove('selected');
    const chk = row.querySelector('.row-check');
    if (chk) chk.checked = false;
  });
}

function syncBulkDock() {
  const dock = document.getElementById('bulkDock');
  const text = document.getElementById('bulkCountText');
  if (state.selected.size > 0) {
    text.textContent = state.selected.size + ' selected';
    dock.classList.add('open');
  } else {
    dock.classList.remove('open');
  }
}

async function executeBulk(action) {
  const ids = Array.from(state.selected);
  if (ids.length === 0) return;

  const runBulk = async () => {
    try {
      const res = await fetch('/api/bookmarks/bulk/', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: action, bookmark_ids: ids })
      });
      if (res.ok) {
        showToast(ids.length + ' bookmarks updated');
        clearBulkSelection();
        refreshAllData();
      } else {
        showToast('Bulk update failed');
      }
    } catch (e) {
      showToast('Bulk update failed');
    }
  };

  if (action === 'delete') {
    showConfirmModal('Delete Selected', `Permanently delete ${ids.length} selected bookmarks?`, runBulk, 'Delete');
    return;
  }
  await runBulk();
}

async function toggleRowRead(id, current) {
  const res = await fetch('/api/bookmarks/' + id + '/', {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ unread: !current })
  });
  if (!res.ok) {
    showToast('Failed to update status');
    return;
  }
  const b = state.bookmarks.find(x => x.id === id);
  if (b) b.unread = !current;
  await refreshAllData();
  showToast(!current ? 'Moved to Read Later' : 'Marked as read', 'Undo', async () => {
    await fetch('/api/bookmarks/' + id + '/', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ unread: current })
    });
    refreshAllData();
  });
}

// Filtering & Sections
function switchSection(sec) {
  state.section = sec;
  state.offset = 0;
  state.activeTag = '';
  state.activeDomain = '';
  document.querySelectorAll('.nav-item').forEach(el => el.classList.remove('active'));
  if (sec === 'all') document.getElementById('navAll').classList.add('active');
  if (sec === 'unread') document.getElementById('navUnread').classList.add('active');
  if (sec === 'archived') document.getElementById('navArchived').classList.add('active');

  document.getElementById('viewTitleHeader').textContent = sec === 'unread' ? 'Read Later' : sec === 'archived' ? 'Archived' : 'All Links';
  document.getElementById('activeTagPill').style.display = 'none';
  document.getElementById('activeDomainPill').style.display = 'none';
  closeMobileSidebar();
  fetchBookmarks();
}

function filterByTag(tagName) {
  state.activeTag = tagName;
  document.getElementById('activeTagText').textContent = '#' + tagName;
  document.getElementById('activeTagPill').style.display = 'inline-flex';
  closeMobileSidebar();
  renderStream();
}

function clearActiveTag() {
  state.activeTag = '';
  document.getElementById('activeTagPill').style.display = 'none';
  renderStream();
}

function filterByDomain(host) {
  state.activeDomain = host;
  document.getElementById('activeDomainText').textContent = host;
  document.getElementById('activeDomainPill').style.display = 'inline-flex';
  closeMobileSidebar();
  renderStream();
}

function clearActiveDomain() {
  state.activeDomain = '';
  document.getElementById('activeDomainPill').style.display = 'none';
  renderStream();
}

function resetFilters() {
  state.searchQuery = '';
  document.getElementById('omnibarInput').value = '';
  switchSection('all');
}

let omnibarTimer;
function handleOmnibarInput(val) {
  clearTimeout(omnibarTimer);
  omnibarTimer = setTimeout(() => {
    state.offset = 0;
    state.searchQuery = val.trim();
    fetchBookmarks();
  }, 200);
}

function changeSort(val) {
  state.sort = val;
  renderStream();
}

function setViewMode(mode) {
  state.viewMode = mode;
  localStorage.setItem('ld_view_mode', mode);
  const feed = document.getElementById('streamContainer');
  const bList = document.getElementById('btnModeList');
  const bCompact = document.getElementById('btnModeCompact');
  const bGrid = document.getElementById('btnModeGrid');

  feed.classList.remove('grid-view', 'compact-view');
  if (bList) bList.classList.remove('active');
  if (bCompact) bCompact.classList.remove('active');
  if (bGrid) bGrid.classList.remove('active');

  if (mode === 'grid') {
    feed.classList.add('grid-view');
    if (bGrid) bGrid.classList.add('active');
  } else if (mode === 'compact') {
    feed.classList.add('compact-view');
    if (bCompact) bCompact.classList.add('active');
  } else {
    if (bList) bList.classList.add('active');
  }
}

// Modal Dialogs & Tag Autocomplete
function openAddModal() {
  document.getElementById('formModalHeading').textContent = 'Add Bookmark';
  document.getElementById('editRecordId').value = '';
  document.getElementById('fieldUrl').value = '';
  document.getElementById('fieldTitle').value = '';
  document.getElementById('fieldDesc').value = '';
  document.getElementById('fieldTags').value = '';
  document.getElementById('fieldUnread').checked = state.settings.default_unread || false;
  document.getElementById('scrapeBanner').classList.remove('active');
  closeTagAutocomplete();
  document.getElementById('addBookmarkModal').classList.add('open');
  setTimeout(() => document.getElementById('fieldUrl').focus(), 80);
}

function editBookmarkDialog(id) {
  const b = state.bookmarks.find(x => x.id === id);
  if (!b) return;
  document.getElementById('formModalHeading').textContent = 'Edit Bookmark';
  document.getElementById('editRecordId').value = b.id;
  document.getElementById('fieldUrl').value = b.url;
  document.getElementById('fieldTitle').value = b.title || '';
  document.getElementById('fieldDesc').value = b.description || '';
  document.getElementById('fieldTags').value = (b.tag_names || []).join(' ');
  document.getElementById('fieldUnread').checked = b.unread || false;
  document.getElementById('scrapeBanner').classList.remove('active');
  closeTagAutocomplete();
  document.getElementById('addBookmarkModal').classList.add('open');
}

function closeAddModal(e) {
  if (!e || e.target.id === 'addBookmarkModal') {
    closeTagAutocomplete();
    document.getElementById('addBookmarkModal').classList.remove('open');
  }
}

function handleTagsInput(val) {
  const parts = val.split(/\s+/);
  const current = (parts[parts.length - 1] || '').replace(/^#/, '').toLowerCase();
  const box = document.getElementById('tagAutocomplete');
  if (!current || state.tags.length === 0) {
    closeTagAutocomplete();
    return;
  }
  const existing = new Set(parts.slice(0, -1).map(p => p.replace(/^#/, '').toLowerCase()));
  const matches = state.tags
    .filter(t => t.name.toLowerCase().includes(current) && !existing.has(t.name.toLowerCase()))
    .slice(0, 6);

  if (matches.length === 0) {
    closeTagAutocomplete();
    return;
  }
  state.tagAcMatches = matches;
  state.tagAcIndex = 0;
  renderTagAutocomplete();
  box.classList.add('open');
}

function renderTagAutocomplete() {
  const box = document.getElementById('tagAutocomplete');
  box.innerHTML = state.tagAcMatches.map((t, i) => `
    <div class="tag-ac-item ${i === state.tagAcIndex ? 'active' : ''}" onmousedown="event.preventDefault(); selectAutoTag('${escapeHtml(t.name)}')">
      <span>#${escapeHtml(t.name)}</span>
    </div>
  `).join('');
}

function handleTagsKeydown(e) {
  const box = document.getElementById('tagAutocomplete');
  if (!box.classList.contains('open') || state.tagAcMatches.length === 0) return;
  if (e.key === 'ArrowDown') {
    e.preventDefault();
    state.tagAcIndex = (state.tagAcIndex + 1) % state.tagAcMatches.length;
    renderTagAutocomplete();
  } else if (e.key === 'ArrowUp') {
    e.preventDefault();
    state.tagAcIndex = (state.tagAcIndex - 1 + state.tagAcMatches.length) % state.tagAcMatches.length;
    renderTagAutocomplete();
  } else if (e.key === 'Tab' || e.key === 'Enter') {
    e.preventDefault();
    selectAutoTag(state.tagAcMatches[state.tagAcIndex].name);
  } else if (e.key === 'Escape') {
    closeTagAutocomplete();
  }
}

function selectAutoTag(tagName) {
  const input = document.getElementById('fieldTags');
  const parts = input.value.split(/\s+/);
  parts[parts.length - 1] = tagName;
  input.value = parts.join(' ') + ' ';
  closeTagAutocomplete();
  input.focus();
}

function closeTagAutocomplete() {
  const box = document.getElementById('tagAutocomplete');
  if (box) box.classList.remove('open');
  state.tagAcMatches = [];
}

// Auto-Tagging Evaluator
function evaluateAutoTags(urlStr) {
  const rulesStr = state.settings.auto_tagging_rules || '';
  if (!rulesStr || !urlStr) return [];
  const lines = rulesStr.split('\n');
  const matchedTags = new Set();
  lines.forEach(line => {
    const parts = line.trim().split(/\s+/);
    if (parts.length >= 2) {
      const pattern = parts[0].toLowerCase();
      if (urlStr.toLowerCase().includes(pattern)) {
        parts.slice(1).forEach(tag => matchedTags.add(tag.replace(/^#/, '')));
      }
    }
  });
  return Array.from(matchedTags);
}

let liveScrapeDebounce;
function inspectLiveUrl(val) {
  clearTimeout(liveScrapeDebounce);
  const banner = document.getElementById('scrapeBanner');
  const bannerText = document.getElementById('scrapeBannerText');
  if (!val || !val.startsWith('http')) {
    banner.classList.remove('active');
    return;
  }

  const autoTags = evaluateAutoTags(val);
  const fTags = document.getElementById('fieldTags');
  if (autoTags.length > 0 && !fTags.value) {
    fTags.value = autoTags.join(' ');
  }

  banner.classList.add('active');
  bannerText.textContent = 'Inspecting webpage metadata...';

  liveScrapeDebounce = setTimeout(async () => {
    try {
      const res = await fetch('/api/bookmarks/check/?url=' + encodeURIComponent(val));
      if (res.ok) {
        const data = await res.json();
        if (data.bookmark) {
          bannerText.textContent = '⚠️ This bookmark is already saved! Saving will update it.';
        } else if (data.metadata) {
          const fTitle = document.getElementById('fieldTitle');
          const fDesc = document.getElementById('fieldDesc');
          if (data.metadata.title && !fTitle.value) fTitle.value = data.metadata.title;
          if (data.metadata.description && !fDesc.value) fDesc.value = data.metadata.description;
          bannerText.textContent = '✓ Title & description automatically extracted!';
          setTimeout(() => banner.classList.remove('active'), 2500);
        }
      }
    } catch (e) {
      banner.classList.remove('active');
    }
  }, 300);
}

async function submitBookmarkForm(e) {
  e.preventDefault();
  const submitBtn = document.getElementById('btnSubmitBookmark');
  if (submitBtn) {
    submitBtn.disabled = true;
    submitBtn.textContent = 'Saving...';
  }

  const id = document.getElementById('editRecordId').value;
  const url = document.getElementById('fieldUrl').value.trim();
  const title = document.getElementById('fieldTitle').value.trim();
  const description = document.getElementById('fieldDesc').value.trim();
  const unread = document.getElementById('fieldUnread').checked;
  const rawTags = document.getElementById('fieldTags').value;
  const tagNames = rawTags.split(/[ ,]+/).map(t => t.trim().replace(/^#/, '')).filter(t => t.length > 0);

  const payload = { url, title, description, unread, tag_names: tagNames };
  const endpoint = id ? '/api/bookmarks/' + id + '/' : '/api/bookmarks/';
  const method = id ? 'PATCH' : 'POST';

  try {
    const res = await fetch(endpoint, {
      method: method,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });
    if (res.ok) {
      closeAddModal();
      showToast(id ? 'Bookmark updated' : 'Bookmark created');
      refreshAllData();
    } else {
      const errData = await res.json().catch(() => ({}));
      showToast(errData.url || errData.detail || 'Failed to save');
    }
  } catch (e) {
    showToast('Failed to save');
  } finally {
    if (submitBtn) {
      submitBtn.disabled = false;
      submitBtn.textContent = 'Save Bookmark';
    }
  }
}

// Command Palette (kept as original)
let spotlightIndex = 0;
function openCommandPalette() {
  document.getElementById('commandModal').classList.add('open');
  const input = document.getElementById('spotlightInput');
  input.value = '';
  spotlightIndex = 0;
  renderSpotlightActions('');
  setTimeout(() => input.focus(), 50);
}

function closeCommandPalette(e) {
  if (!e || e.target.id === 'commandModal') {
    document.getElementById('commandModal').classList.remove('open');
  }
}

function handleSpotlightInput(val) {
  spotlightIndex = 0;
  renderSpotlightActions(val.toLowerCase().trim());
}

function renderSpotlightActions(query) {
  const container = document.getElementById('spotlightResults');
  const actions = [
    { label: 'Create New Bookmark', desc: 'Add a new URL to your library', icon: '+', action: () => { closeCommandPalette(); openAddModal(); } },
    { label: 'View Read Later (Inbox)', desc: 'Filter unread articles', icon: '📥', action: () => { closeCommandPalette(); switchSection('unread'); } },
    { label: 'View All Bookmarks', desc: 'Display complete collection', icon: '⚡', action: () => { closeCommandPalette(); switchSection('all'); } },
    { label: 'View Archive', desc: 'Browse archived links', icon: '🗄️', action: () => { closeCommandPalette(); switchSection('archived'); } },
    { label: 'Toggle Theme', desc: 'Switch between Dark and Light mode', icon: '🌓', action: () => { closeCommandPalette(); toggleTheme(); } },
    { label: 'Keyboard Shortcuts Cheat Sheet', desc: 'View all keyboard power keys', icon: '⌨️', action: () => { closeCommandPalette(); openShortcutsModal(); } },
    { label: 'Settings & Preferences', desc: 'Full profile, theme, date & tag settings', icon: '⚙️', action: () => { closeCommandPalette(); openSettingsModal(); } },
    { label: 'Export Bookmarks HTML', desc: 'Download Netscape HTML file', icon: '💾', action: () => { window.location = '/settings/export'; } }
  ];

  const matches = actions.filter(a => !query || a.label.toLowerCase().includes(query) || a.desc.toLowerCase().includes(query));

  container.innerHTML = matches.map((m, idx) => `
    <div class="spotlight-item ${idx === spotlightIndex ? 'active' : ''}" onclick="window.spotlightAction(${idx})">
      <div style="display:flex; align-items:center; gap:0.75rem;">
        <span style="font-size:1.1rem;">${m.icon}</span>
        <div>
          <div style="font-weight:600; color:var(--text);">${escapeHtml(m.label)}</div>
          <div style="font-size:0.75rem; color:var(--text-muted);">${escapeHtml(m.desc)}</div>
        </div>
      </div>
      <span class="kbd-chip">↵</span>
    </div>
  `).join('');

  window.activeSpotlightMatches = matches;
}

window.spotlightAction = (idx) => {
  if (window.activeSpotlightMatches && window.activeSpotlightMatches[idx]) {
    window.activeSpotlightMatches[idx].action();
  }
};

// Modals
function openShortcutsModal() { document.getElementById('shortcutsModal').classList.add('open'); }
function closeShortcutsModal(e) {
  if (!e || e.target.id === 'shortcutsModal') document.getElementById('shortcutsModal').classList.remove('open');
}
function openSettingsModal() {
  populateSettingsForm(state.settings);
  document.getElementById('settingsModal').classList.add('open');
}
function closeSettingsModal(e) {
  if (!e || e.target.id === 'settingsModal') document.getElementById('settingsModal').classList.remove('open');
}

function copyToken() {
  const box = document.getElementById('apiTokenBox');
  copyText(box.value, 'API Token copied for browser extension!');
}

// Global Hotkeys
function registerGlobalHotkeys() {
  window.addEventListener('keydown', (e) => {
    const isSpotlightOpen = document.getElementById('commandModal').classList.contains('open');
    if (isSpotlightOpen) {
      if (e.key === 'ArrowDown') {
        e.preventDefault();
        if (window.activeSpotlightMatches && window.activeSpotlightMatches.length > 0) {
          spotlightIndex = (spotlightIndex + 1) % window.activeSpotlightMatches.length;
          renderSpotlightActions(document.getElementById('spotlightInput').value.toLowerCase().trim());
        }
        return;
      }
      if (e.key === 'ArrowUp') {
        e.preventDefault();
        if (window.activeSpotlightMatches && window.activeSpotlightMatches.length > 0) {
          spotlightIndex = (spotlightIndex - 1 + window.activeSpotlightMatches.length) % window.activeSpotlightMatches.length;
          renderSpotlightActions(document.getElementById('spotlightInput').value.toLowerCase().trim());
        }
        return;
      }
      if (e.key === 'Enter') {
        e.preventDefault();
        window.spotlightAction(spotlightIndex);
        return;
      }
    }

    if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
      if (e.key === 'Escape') e.target.blur();
      return;
    }

    if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
      e.preventDefault();
      openCommandPalette();
      return;
    }

    if (e.key === '/') {
      e.preventDefault();
      document.getElementById('omnibarInput').focus();
    } else if (e.key === 'n' || e.key === 'c') {
      e.preventDefault();
      openAddModal();
    } else if (e.key === '?') {
      e.preventDefault();
      openShortcutsModal();
    } else if (e.key === '1') {
      setViewMode('list');
    } else if (e.key === '2') {
      setViewMode('compact');
    } else if (e.key === '3') {
      setViewMode('grid');
    } else if (e.key === 'j' || e.key === 'ArrowDown') {
      e.preventDefault();
      if (state.filteredBookmarks.length > 0) {
        const prevEl = document.getElementById('stream-row-' + state.highlightedIndex);
        if (prevEl) prevEl.classList.remove('keyboard-active');
        state.highlightedIndex = Math.min(state.highlightedIndex + 1, state.filteredBookmarks.length - 1);
        const el = document.getElementById('stream-row-' + state.highlightedIndex);
        if (el) {
          el.classList.add('keyboard-active');
          el.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
        }
      }
    } else if (e.key === 'k' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (state.filteredBookmarks.length > 0) {
        const prevEl = document.getElementById('stream-row-' + state.highlightedIndex);
        if (prevEl) prevEl.classList.remove('keyboard-active');
        state.highlightedIndex = Math.max(state.highlightedIndex - 1, 0);
        const el = document.getElementById('stream-row-' + state.highlightedIndex);
        if (el) {
          el.classList.add('keyboard-active');
          el.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
        }
      }
    } else if (e.key === ' ') {
      e.preventDefault();
      if (state.filteredBookmarks[state.highlightedIndex]) {
        const b = state.filteredBookmarks[state.highlightedIndex];
        if (state.activeBookmarkId === b.id) closeInspector();
        else inspectBookmark(b.id);
      }
    } else if (e.key === 'Enter' || e.key === 'o') {
      if (state.filteredBookmarks[state.highlightedIndex]) {
        const target = state.settings.bookmark_link_target || '_blank';
        const url = safeUrl(state.filteredBookmarks[state.highlightedIndex].url);
        if (url !== '#') window.open(url, target, 'noopener');
      }
    } else if (e.key === 'e') {
      if (state.filteredBookmarks[state.highlightedIndex]) {
        editBookmarkDialog(state.filteredBookmarks[state.highlightedIndex].id);
      }
    } else if (e.key === 'u') {
      if (state.filteredBookmarks[state.highlightedIndex]) {
        const b = state.filteredBookmarks[state.highlightedIndex];
        toggleRowRead(b.id, b.unread);
      }
    } else if (e.key === 'a') {
      if (state.filteredBookmarks[state.highlightedIndex]) {
        toggleArchiveBookmark(state.filteredBookmarks[state.highlightedIndex].id);
      }
    } else if (e.key === 'x') {
      if (state.filteredBookmarks[state.highlightedIndex]) {
        toggleSelect(state.filteredBookmarks[state.highlightedIndex].id, state.highlightedIndex);
      }
    } else if (e.key === 'Escape') {
      closeAddModal();
      closeShortcutsModal();
      closeSettingsModal();
      closeCommandPalette();
      closeConfirmModal();
      closeInspector();
      closeMobileSidebar();
      clearBulkSelection();
    }
  });
}

// Helpers
async function toggleTheme() {
  const isLight = document.body.getAttribute('data-theme') === 'light';
  const nextTheme = isLight ? 'dark' : 'light';
  if (nextTheme === 'light') {
    document.body.setAttribute('data-theme', 'light');
  } else {
    document.body.removeAttribute('data-theme');
  }
  localStorage.setItem('ld_theme', nextTheme);
  if (state.settings) {
    state.settings.theme = nextTheme;
    try {
      await fetch('/api/user/profile/', {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ theme: nextTheme })
      });
    } catch (e) {}
  }
}

function safeUrl(raw) {
  if (!raw) return '#';
  try {
    const u = new URL(raw);
    if (u.protocol === 'http:' || u.protocol === 'https:') {
      return escapeHtml(raw);
    }
  } catch (e) {}
  return '#';
}

function copyText(str, msg) {
  navigator.clipboard.writeText(str).then(() => {
    showToast(msg || 'Copied to clipboard');
  });
}

function showToast(msg, undoLabel, undoFn) {
  const tray = document.getElementById('toastTray');
  const el = document.createElement('div');
  el.className = 'toast-msg';

  const textSpan = document.createElement('span');
  textSpan.textContent = msg;
  el.appendChild(textSpan);

  if (undoLabel && typeof undoFn === 'function') {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'toast-undo-btn';
    btn.textContent = undoLabel;
    btn.onclick = () => {
      el.remove();
      undoFn();
    };
    el.appendChild(btn);
  }

  tray.appendChild(el);
  requestAnimationFrame(() => el.classList.add('show'));
  setTimeout(() => {
    el.classList.remove('show');
    setTimeout(() => el.remove(), 250);
  }, undoLabel ? 4200 : 2400);
}

function getHostname(urlStr) {
  try {
    return new URL(urlStr).hostname.replace(/^www\./, '');
  } catch (e) { return 'link'; }
}

function formatTimeAgo(dateStr) {
  if (!dateStr) return '';
  const diffSec = Math.floor((Date.now() - new Date(dateStr)) / 1000);
  if (diffSec < 60) return 'Just now';
  if (diffSec < 3600) return Math.floor(diffSec / 60) + 'm ago';
  if (diffSec < 86400) return Math.floor(diffSec / 3600) + 'h ago';
  if (diffSec < 604800) return Math.floor(diffSec / 86400) + 'd ago';
  return new Date(dateStr).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
}

function hashCode(str) {
  let hash = 0;
  for (let i = 0; i < str.length; i++) {
    hash = (hash << 5) - hash + str.charCodeAt(i);
    hash |= 0;
  }
  return hash;
}

function escapeHtml(str) {
  if (!str) return '';
  return String(str).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#039;');
}
