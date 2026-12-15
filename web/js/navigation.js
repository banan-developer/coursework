// The link is only a convenience: every admin route also checks rights in Go.
(async () => {
  const nav = document.querySelector('.sidebar-nav');
  if (!nav || nav.querySelector('a[href="/admin"]')) return;
  try {
    const response = await fetch('/api/profile', { credentials: 'same-origin', cache: 'no-store' });
    if (!response.ok || (await response.json()).access_role !== 'admin') return;
    const link = document.createElement('a');
    link.href = '/admin'; link.className = 'nav-item';
    link.innerHTML = '<i class="fas fa-shield-halved"></i><span>Администрирование</span>';
    nav.appendChild(link);
  } catch (error) { console.error('Не удалось загрузить навигацию', error); }
})();
