// app.js: progressive Ajax for the OTP login flow (POST /api/login, POST /api/verify).
(() => {
  const loginForm = document.getElementById('login-form');
  if (!loginForm) return; // not on the login page

  const verifyForm = document.getElementById('verify-form');
  const errorEl = document.getElementById('error');

  async function postJSON(url, data) {
    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(body.error || 'Request failed');
    return body;
  }

  function showError(message) {
    errorEl.textContent = message;
    errorEl.hidden = false;
  }

  loginForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    errorEl.hidden = true;
    const email = document.getElementById('email').value;
    try {
      await postJSON('/api/login', { email });
      document.getElementById('sent-to').textContent = email;
      verifyForm.dataset.email = email;
      loginForm.hidden = true;
      verifyForm.hidden = false;
      document.getElementById('code').focus();
    } catch (err) {
      showError(err.message);
    }
  });

  verifyForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    errorEl.hidden = true;
    try {
      const body = await postJSON('/api/verify', {
        email: verifyForm.dataset.email,
        code: document.getElementById('code').value,
      });
      window.location.href = body.redirect;
    } catch (err) {
      showError(err.message);
    }
  });
})();
