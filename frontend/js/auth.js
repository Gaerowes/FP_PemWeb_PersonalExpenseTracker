/* auth.js – Login & Register behaviour (mock authentication) */
(function () {
  if (Auth.current()) { location.replace('dashboard.html'); return; }
  const emailOk = v => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v);
  const set = (input, msg) => {
    const f = input.closest('.field'); f.classList.toggle('invalid', !!msg);
    f.querySelector('.error').textContent = msg || ''; return !msg;
  };
  const formError = (form, msg) => { const e = form.querySelector('.form-error'); e.textContent = msg; e.style.display = msg ? 'block' : 'none'; };

  // Show / hide password
  document.querySelectorAll('[data-toggle-password]').forEach(btn => btn.addEventListener('click', () => {
    const input = btn.parentElement.querySelector('input'); const show = input.type === 'password';
    input.type = show ? 'text' : 'password'; btn.textContent = show ? 'Hide' : 'Show';
  }));

  const login = document.getElementById('loginForm');
  if (login) login.addEventListener('submit', e => {
    e.preventDefault(); formError(login, '');
    const email = login.email, pw = login.password;
    const ok = [set(email, emailOk(email.value.trim()) ? '' : 'Enter a valid email address.'),
                set(pw, pw.value ? '' : 'Password is required.')].every(Boolean);
    if (!ok) return;
    try { Auth.login(email.value.trim(), pw.value, login.remember.checked); location.href = 'dashboard.html'; }
    catch (err) { formError(login, err.message); }
  });

  const reg = document.getElementById('registerForm');
  if (reg) reg.addEventListener('submit', e => {
    e.preventDefault(); formError(reg, '');
    const { name, email, password, confirm } = reg;
    const ok = [set(name, name.value.trim().length >= 2 ? '' : 'Enter your full name.'),
                set(email, emailOk(email.value.trim()) ? '' : 'Enter a valid email address.'),
                set(password, password.value.length >= 8 ? '' : 'Password must be at least 8 characters.'),
                set(confirm, confirm.value === password.value ? '' : 'Passwords do not match.')].every(Boolean);
    if (!ok) return;
    try { Auth.register(name.value.trim(), email.value.trim(), password.value); Auth.login(email.value.trim(), password.value, true); location.href = 'dashboard.html'; }
    catch (err) { formError(reg, err.message); }
  });
})();
