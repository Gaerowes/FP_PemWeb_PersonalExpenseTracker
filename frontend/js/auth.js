
/* =========================================================================
   auth.js – Backend login and registration.
   ========================================================================= */

(async function () {
  const emailOk = value =>
    /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);

  const setError = (input, message) => {
    const field = input.closest('.field');

    if (!field) return !message;

    field.classList.toggle('invalid', !!message);

    const error = field.querySelector('.error');

    if (error) {
      error.textContent = message || '';
    }

    return !message;
  };

  const formError = (form, message) => {
    const element = form.querySelector('.form-error');

    if (!element) return;

    element.textContent = message || '';
    element.style.display = message ? 'block' : 'none';
  };

  // Show / hide password controls.
  document.querySelectorAll('[data-toggle-password]').forEach(button => {
    button.addEventListener('click', () => {
      const input = button.parentElement.querySelector('input');

      const show = input.type === 'password';

      input.type = show ? 'text' : 'password';
      button.textContent = show ? 'Hide' : 'Show';
    });
  });

  const login = document.getElementById('loginForm');
  const register = document.getElementById('registerForm');

  // If the user already has a valid backend session,
  // redirect them away from the login/register page.
  try {
    const currentUser = await Auth.init();

    if (currentUser) {
      location.replace('dashboard.html');
      return;
    }
  } catch (error) {
    console.warn('Could not restore existing session:', error);
  }

  /* ---------- Login ---------- */

  if (login) {
    login.addEventListener('submit', async event => {
      event.preventDefault();

      formError(login, '');

      const email = login.elements.email;
      const password = login.elements.password;

      const valid = [
        setError(
          email,
          emailOk(email.value.trim())
            ? ''
            : 'Enter a valid email address.'
        ),

        setError(
          password,
          password.value
            ? ''
            : 'Password is required.'
        )
      ].every(Boolean);

      if (!valid) return;

      const button = login.querySelector('[type="submit"]');

      button.disabled = true;

      try {
        await Auth.login(
          email.value.trim(),
          password.value
        );

        location.href = 'dashboard.html';

      } catch (error) {
        formError(
          login,
          error.message || 'Unable to log in.'
        );

      } finally {
        button.disabled = false;
      }
    });
  }

  /* ---------- Registration ---------- */

  if (register) {
    register.addEventListener('submit', async event => {
      event.preventDefault();

      formError(register, '');

      const name = register.elements.name;
      const email = register.elements.email;
      const password = register.elements.password;
      const confirm = register.elements.confirm;

      const valid = [
        setError(
          name,
          name.value.trim().length >= 2
            ? ''
            : 'Enter your full name.'
        ),

        setError(
          email,
          emailOk(email.value.trim())
            ? ''
            : 'Enter a valid email address.'
        ),

        setError(
          password,
          password.value.length >= 8
            ? ''
            : 'Password must be at least 8 characters.'
        ),

        setError(
          confirm,
          confirm.value === password.value
            ? ''
            : 'Passwords do not match.'
        )
      ].every(Boolean);

      if (!valid) return;

      const button = register.querySelector('[type="submit"]');

      button.disabled = true;

      try {
        // Registration creates the account but does not create
        // an authenticated session. Login immediately afterwards.
        await Auth.register(
          name.value.trim(),
          email.value.trim(),
          password.value
        );

        await Auth.login(
          email.value.trim(),
          password.value
        );

        location.href = 'dashboard.html';

      } catch (error) {
        formError(
          register,
          error.message || 'Unable to create account.'
        );

      } finally {
        button.disabled = false;
      }
    });
  }
})();
