const API = '/api/ideas';
let offset = 0;
const LIMIT = 20;
let exhausted = false;
let loading = false;
let today = '';

export function resetState() { offset = 0; exhausted = false; loading = false; today = ''; }

export function renderIdeas(ideas) {
  const list = document.getElementById('ideas-list');
  const empty = document.getElementById('empty-state');

  ideas.forEach(idea => {
    const li = document.createElement('li');
    li.className = 'idea-card' + (idea.date === today ? ' today' : '');
    li.innerHTML = `<div class="idea-date">${fmtDate(idea.date)}</div><div class="idea-content">${escHtml(idea.content)}</div>`;
    list.appendChild(li);
  });

  if (empty) empty.hidden = list.children.length > 0;
}

export async function loadMore() {
  if (exhausted || loading) return;
  loading = true;
  try {
    const res = await fetch(`${API}?offset=${offset}&limit=${LIMIT}`);
    if (!res.ok) return;
    const data = await res.json();
    renderIdeas(data.ideas);
    offset += data.ideas.length;
    if (offset >= data.total) exhausted = true;
  } finally {
    loading = false;
  }
}

export async function initTodayForm() {
  today = new Date().toISOString().slice(0, 10);
  const label = document.getElementById('today-label');
  if (label) label.textContent = fmtDate(today);

  const ta = document.getElementById('today-input');
  const btn = document.getElementById('today-save');
  if (!ta || !btn) return;

  // pre-fill if exists
  try {
    const res = await fetch(`${API}/${today}`);
    if (res.ok) {
      const idea = await res.json();
      ta.value = idea.content;
    }
  } catch (_) {}

  btn.addEventListener('click', async () => {
    const content = ta.value.trim();
    if (!content) { ta.focus(); return; }
    btn.disabled = true;
    try {
      const res = await fetch(`${API}/${today}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content }),
      });
      if (!res.ok) { alert('Save failed'); return; }
      const idea = await res.json();
      // update or prepend card
      const existing = document.querySelector(`.idea-card.today`);
      if (existing) {
        existing.querySelector('.idea-content').textContent = idea.content;
      } else {
        renderIdeas([idea]);
        const list = document.getElementById('ideas-list');
        list.insertBefore(list.lastChild, list.firstChild);
      }
    } finally {
      btn.disabled = false;
    }
  });
}

function fmtDate(iso) {
  const [y, m, d] = iso.split('-');
  return `${d}.${m}.${y}`;
}

function escHtml(s) {
  return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}

// Auto-init when loaded as script (not in test env)
if (typeof document !== 'undefined' && document.getElementById('ideas-list')) {
  initTodayForm().then(() => loadMore());

  const sentinel = document.getElementById('sentinel');
  if (sentinel && 'IntersectionObserver' in window) {
    new IntersectionObserver(entries => {
      if (entries[0].isIntersecting) loadMore();
    }).observe(sentinel);
  }
}
