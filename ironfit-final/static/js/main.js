/* ============================================================
   IRONFIT — main.js
   Replaces React state: navbar toggle, toasts, form helpers
   ============================================================ */

// ── Navbar hamburger ─────────────────────────────────────────
(function () {
  const hamburger = document.getElementById('hamburger');
  const mobileMenu = document.getElementById('mobileMenu');
  const icon = document.getElementById('hamburgerIcon');

  if (!hamburger) return;

  hamburger.addEventListener('click', function () {
    const open = mobileMenu.classList.toggle('open');
    // swap icon between menu and x
    icon.setAttribute('data-lucide', open ? 'x' : 'menu');
    lucide.createIcons();
  });

  // Close on nav link click
  document.querySelectorAll('.mobile-link').forEach(function (link) {
    link.addEventListener('click', function () {
      mobileMenu.classList.remove('open');
      icon.setAttribute('data-lucide', 'menu');
      lucide.createIcons();
    });
  });
})();

// ── Toast system ─────────────────────────────────────────────
(function () {
  const container = document.createElement('div');
  container.id = 'toast-container';
  document.body.appendChild(container);
})();

function showToast(message, type) {
  type = type || 'success';
  const container = document.getElementById('toast-container');
  const toast = document.createElement('div');
  toast.className = 'toast toast--' + type;
  toast.textContent = message;
  container.appendChild(toast);
  setTimeout(function () {
    toast.style.opacity = '0';
    toast.style.transition = 'opacity .3s';
    setTimeout(function () { toast.remove(); }, 300);
  }, 3500);
}

// ── Logout ───────────────────────────────────────────────────
async function handleLogout() {
  try {
    const res = await fetch('/api/logout', { method: 'POST' });
    const json = await res.json();
    window.location.href = json.redirect || '/';
  } catch {
    showToast('Logout failed', 'error');
  }
}

// ── Scroll-triggered fade-in ─────────────────────────────────
(function () {
  const observer = new IntersectionObserver(function (entries) {
    entries.forEach(function (entry) {
      if (entry.isIntersecting) {
        entry.target.style.animationPlayState = 'running';
        observer.unobserve(entry.target);
      }
    });
  }, { threshold: 0.1 });

  // Pause animations until element is in view (mirrors whileInView)
  document.querySelectorAll('.card, .stat, .program-card').forEach(function (el) {
    el.style.animationPlayState = 'paused';
    observer.observe(el);
  });
})();
