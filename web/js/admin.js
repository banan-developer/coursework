Vue.createApp({
  data() {
    return {
      currentUser: {}, mobileMenuOpen: false,
      period: { from: '', to: '' },
      report: { period: { from: '', to: '' }, totals: { users: 0, messages: 0, posts: 0, personal_chats: 0, group_chats: 0 }, activity: [] },
      reportLoading: true, loading: true, deleting: null,
      error: '', notice: '', tab: 'users', search: '', roleFilter: '', rows: [], loadID: 0,
      tabs: [{ key: 'users', label: 'Пользователи' }, { key: 'posts', label: 'Стена' }, { key: 'messages', label: 'Сообщения' }]
    };
  },
  computed: {
    exportUrl() { return '/api/admin/report?' + new URLSearchParams({ ...this.report.period, format: 'csv' }); },
    periodLabel() {
      const { from, to } = this.report.period;
      if (!from && !to) return 'за всё время';
      return `${from ? 'с ' + from : 'с начала работы'} ${to ? 'по ' + to : 'по текущую дату'}`;
    }
  },
  async mounted() {
    try {
      this.currentUser = await this.api('/api/profile');
      await Promise.all([this.loadReport(), this.loadRows()]);
    } catch (error) { this.error = error.message; }
  },
  methods: {
    async api(url, options = {}) {
      const response = await fetch(url, { credentials: 'same-origin', cache: 'no-store', ...options });
      if (response.status === 401) { window.location.replace('/login'); throw new Error('Войдите в учётную запись'); }
      if (!response.ok) {
        if (response.status === 403) throw new Error('Недостаточно прав. Войдите как администратор.');
        throw new Error((await response.text()).trim() || 'Не удалось выполнить запрос');
      }
      return response.status === 204 ? null : response.json();
    },
    async loadReport(period = this.period) {
      this.reportLoading = true; this.error = '';
      try {
        this.report = await this.api('/api/admin/report?' + new URLSearchParams(period));
      } catch (error) { this.error = error.message; }
      finally { this.reportLoading = false; }
    },
    async resetPeriod() { this.period = { from: '', to: '' }; await this.loadReport(); },
    async loadRows() {
      const loadID = ++this.loadID;
      this.loading = true; this.error = '';
      const params = new URLSearchParams({ q: this.search });
      if (this.tab === 'users') params.set('access_role', this.roleFilter);
      try {
        const rows = await this.api(`/api/admin/${this.tab}?${params}`);
        if (loadID === this.loadID) this.rows = rows;
      } catch (error) { if (loadID === this.loadID) this.error = error.message; }
      finally { if (loadID === this.loadID) this.loading = false; }
    },
    async selectTab(tab) { this.tab = tab; this.rows = []; this.search = ''; this.roleFilter = ''; this.notice = ''; await this.loadRows(); },
    async resetSearch() { this.search = ''; this.roleFilter = ''; await this.loadRows(); },
    async remove(row) {
      const tab = this.tab;
      const question = tab === 'users'
        ? `Удалить аккаунт «${row.name}»? Его сообщения, записи стены, дружба и личные диалоги будут удалены. Группы с другими участниками сохранятся и получат нового владельца.`
        : `Удалить ${tab === 'posts' ? 'запись стены' : 'сообщение'} №${row.id} автора «${row.author}»?`;
      if (!window.confirm(question)) return;
      this.deleting = row.id; this.error = ''; this.notice = '';
      try {
        const result = await this.api(`/api/admin/${tab}?id=${row.id}`, { method: 'DELETE' });
        this.notice = tab === 'users' ? `Аккаунт удалён. Передано групп: ${result.transferred_groups}.` : 'Публикация удалена.';
        await Promise.all([this.loadRows(), this.loadReport(this.report.period)]);
      } catch (error) { this.error = error.message; }
      finally { this.deleting = null; }
    },
    printReport() { window.print(); }
  }
}).mount('#admin-app');
