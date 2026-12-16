
/* =========================================
   Admin Dashboard
   User management and role administration
   ========================================= */

(function () {
    'use strict';

    let users = [];

    const elements = {
        totalUsers: document.getElementById('totalUsers'),
        totalAdmins: document.getElementById('totalAdmins'),
        totalActive: document.getElementById('totalActive'),
        totalSuspended: document.getElementById('totalSuspended'),

        search: document.getElementById('searchUsers'),
        roleFilter: document.getElementById('filterRole'),
        statusFilter: document.getElementById('filterStatus'),

        table: document.getElementById('usersTableBody'),
        userCount: document.getElementById('userCount'),

        refresh: document.getElementById('refreshUsers'),
        notice: document.getElementById('adminNotice')
    };

    function showNotice(message) {
        elements.notice.textContent = message;
        elements.notice.hidden = false;
    }

    function hideNotice() {
        elements.notice.textContent = '';
        elements.notice.hidden = true;
    }

    function formatDate(value) {
        if (!value) return '—';

        const date = new Date(value);

        if (Number.isNaN(date.getTime())) {
            return '—';
        }

        return date.toLocaleDateString('en-GB', {
            day: '2-digit',
            month: 'short',
            year: 'numeric'
        });
    }

    function getCurrentUserID() {
        return String(Auth.current()?.id ?? '');
    }

    /* ---------- Statistics ---------- */

    function renderStatistics() {
        const total = users.length;

        const admins = users.filter(
            user => user.role === 'admin'
        ).length;

        const active = users.filter(
            user => user.status === 'active'
        ).length;

        const suspended = users.filter(
            user => user.status === 'suspended'
        ).length;

        elements.totalUsers.textContent = total;
        elements.totalAdmins.textContent = admins;
        elements.totalActive.textContent = active;
        elements.totalSuspended.textContent = suspended;
    }

    /* ---------- Filtering ---------- */

    function getFilteredUsers() {
        const query = elements.search.value
            .trim()
            .toLowerCase();

        const role = elements.roleFilter.value;
        const status = elements.statusFilter.value;

        return users.filter(user => {
            const matchesSearch =
                user.full_name.toLowerCase().includes(query) ||
                user.email.toLowerCase().includes(query);

            const matchesRole =
                role === 'all' || user.role === role;

            const matchesStatus =
                status === 'all' || user.status === status;

            return (
                matchesSearch &&
                matchesRole &&
                matchesStatus
            );
        });
    }

    /* ---------- User table ---------- */

    function renderTable() {
        const filtered = getFilteredUsers();
        const currentUserID = getCurrentUserID();

        if (filtered.length === 0) {
            elements.table.innerHTML = `
                <tr>
                    <td colspan="5" class="empty">
                        No users found.
                    </td>
                </tr>
            `;

            elements.userCount.textContent =
                `Showing 0 of ${users.length} users`;

            return;
        }

        elements.table.innerHTML = filtered.map(user => {
            const id = String(user.id);
            const isSelf = id === currentUserID;

            const safeName = Util.esc(user.full_name);
            const safeEmail = Util.esc(user.email);
            const initial = Util.esc(
                (user.full_name || '?').charAt(0).toUpperCase()
            );

            return `
                <tr data-user-row="${Util.esc(id)}">

                    <td>
                        <div class="admin-user">
                            <div class="admin-user-avatar">
                                ${initial}
                            </div>

                            <div class="admin-user-info">
                                <div class="admin-user-name">
                                    ${safeName}

                                    ${
                                        isSelf
                                            ? '<span class="admin-self-label">(You)</span>'
                                            : ''
                                    }
                                </div>

                                <div class="admin-user-email">
                                    ${safeEmail}
                                </div>
                            </div>
                        </div>
                    </td>

                    <td>
                        <select
                            class="input admin-role-select"
                            data-role-select
                            aria-label="Role for ${safeEmail}"
                            ${isSelf ? 'disabled' : ''}
                        >
                            <option
                                value="user"
                                ${user.role === 'user' ? 'selected' : ''}
                            >
                                User
                            </option>

                            <option
                                value="admin"
                                ${user.role === 'admin' ? 'selected' : ''}
                            >
                                Admin
                            </option>
                        </select>
                    </td>

                    <td>
                        <select
                            class="input admin-status-select"
                            data-status-select
                            aria-label="Status for ${safeEmail}"
                            ${isSelf ? 'disabled' : ''}
                        >
                            <option
                                value="active"
                                ${user.status === 'active' ? 'selected' : ''}
                            >
                                Active
                            </option>

                            <option
                                value="suspended"
                                ${user.status === 'suspended' ? 'selected' : ''}
                            >
                                Suspended
                            </option>
                        </select>
                    </td>

                    <td>
                        ${formatDate(user.created_at)}
                    </td>

                    <td>
                        <button
                            class="btn btn-sm admin-save-btn"
                            type="button"
                            data-save-user="${Util.esc(id)}"
                            ${isSelf ? 'disabled' : ''}
                        >
                            Save
                        </button>
                    </td>

                </tr>
            `;
        }).join('');

        elements.userCount.textContent =
            `Showing ${filtered.length} of ${users.length} users`;
    }

    function render() {
        renderStatistics();
        renderTable();
    }

    /* ---------- Load users ---------- */

    async function loadUsers() {
        hideNotice();

        elements.table.innerHTML = `
            <tr>
                <td colspan="5" class="empty">
                    Loading users...
                </td>
            </tr>
        `;

        elements.refresh.disabled = true;

        try {
            const result = await request('/api/admin/users');

            if (!Array.isArray(result?.users)) {
                throw new Error('Invalid users response from server.');
            }

            users = result.users;
            render();

        } catch (error) {
            console.error('Failed to load users:', error);

            if (error.status === 401) {
                location.replace(ROOT + 'login.html');
                return;
            }

            if (error.status === 403) {
                location.replace(ROOT + 'dashboard.html');
                return;
            }

            showNotice(
                error.message || 'Failed to load users. Please try again.'
            );

            elements.table.innerHTML = `
                <tr>
                    <td colspan="5" class="empty">
                        Unable to load users.
                    </td>
                </tr>
            `;

        } finally {
            elements.refresh.disabled = false;
        }
    }

    /* ---------- Save user changes ---------- */

    async function saveUser(button) {
        const id = button.dataset.saveUser;

        const user = users.find(
            item => String(item.id) === id
        );

        if (!user) {
            Toast.show('User not found.', 'error');
            return;
        }

        if (id === getCurrentUserID()) {
            Toast.show(
                'You cannot modify your own account.',
                'error'
            );
            return;
        }

        const row = button.closest('[data-user-row]');

        const role = row.querySelector(
            '[data-role-select]'
        ).value;

        const status = row.querySelector(
            '[data-status-select]'
        ).value;

        if (
            role === user.role &&
            status === user.status
        ) {
            Toast.show('No changes to save.', 'error');
            return;
        }

        if (
            status === 'suspended' &&
            user.status !== 'suspended'
        ) {
            const confirmed = confirm(
                `Suspend the account of ${user.full_name}?`
            );

            if (!confirmed) {
                renderTable();
                return;
            }
        }

        const originalText = button.textContent;

        button.disabled = true;
        button.textContent = 'Saving...';

        try {
            const result = await request(
                `/api/admin/users/${encodeURIComponent(id)}`,
                {
                    method: 'PATCH',
                    body: JSON.stringify({
                        role,
                        status
                    })
                }
            );

            if (!result?.user) {
                throw new Error('Invalid update response from server.');
            }

            const updatedUser = result.user;

            users = users.map(item =>
                String(item.id) === id
                    ? updatedUser
                    : item
            );

            render();

            Toast.show(
                `Updated ${updatedUser.full_name} successfully.`
            );

        } catch (error) {
            console.error('Failed to update user:', error);

            Toast.show(
                error.message || 'Failed to update user.',
                'error'
            );

            button.disabled = false;
            button.textContent = originalText;
        }
    }

    /* ---------- Event listeners ---------- */

    elements.search.addEventListener(
        'input',
        renderTable
    );

    elements.roleFilter.addEventListener(
        'change',
        renderTable
    );

    elements.statusFilter.addEventListener(
        'change',
        renderTable
    );

    elements.refresh.addEventListener(
        'click',
        loadUsers
    );

    elements.table.addEventListener('click', event => {
        const button = event.target.closest('[data-save-user]');

        if (!button || button.disabled) return;

        saveUser(button);
    });

    /* ---------- Initialization ---------- */

    async function initialize() {
        try {
            const ready = await window.AppReady;

            if (!ready) return;

            const currentUser = Auth.current();

            if (currentUser?.role !== 'admin') {
                location.replace(ROOT + 'dashboard.html');
                return;
            }

            await loadUsers();

        } catch (error) {
            console.error('Admin initialization failed:', error);

            showNotice(
                'Unable to initialize the Admin Dashboard.'
            );
        }
    }

    initialize();

})();
