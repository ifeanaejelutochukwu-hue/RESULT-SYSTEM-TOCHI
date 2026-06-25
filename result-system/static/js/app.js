/**
 * app.js — Shared utility functions for the UniResult Academic Portal.
 * These helpers are available on every page (loaded via layout.html).
 */

/* ---- Modal Utilities ---- */

/**
 * Opens a modal dialog by adding the 'open' CSS class.
 * @param {string} id - The ID of the modal overlay element.
 */
function openModal(id) {
  const el = document.getElementById(id);
  if (el) el.classList.add('open');
}

/**
 * Closes a modal dialog by removing the 'open' CSS class.
 * @param {string} id - The ID of the modal overlay element.
 */
function closeModal(id) {
  const el = document.getElementById(id);
  if (el) el.classList.remove('open');
}

// Close modal when clicking outside the modal box
document.addEventListener('click', function(e) {
  if (e.target.classList.contains('modal-overlay')) {
    e.target.classList.remove('open');
  }
});

// Close modal on Escape key
document.addEventListener('keydown', function(e) {
  if (e.key === 'Escape') {
    document.querySelectorAll('.modal-overlay.open').forEach(function(el) {
      el.classList.remove('open');
    });
  }
});

/* ---- Toast Notification ---- */

/**
 * Shows a brief notification toast at the bottom-right of the screen.
 * @param {string} message - The message to display.
 * @param {number} [duration=3000] - How long to show the toast in ms.
 */
function showToast(message, duration = 3000) {
  // Remove any existing toast
  const existing = document.querySelector('.toast');
  if (existing) existing.remove();

  const toast = document.createElement('div');
  toast.className = 'toast';
  toast.textContent = message;
  document.body.appendChild(toast);

  // Trigger CSS transition
  requestAnimationFrame(() => {
    requestAnimationFrame(() => toast.classList.add('show'));
  });

  setTimeout(() => {
    toast.classList.remove('show');
    setTimeout(() => toast.remove(), 300);
  }, duration);
}

/* ---- Form Error Helpers ---- */

/**
 * Displays an error message in a form error paragraph.
 * @param {string} id - The ID of the error display element.
 * @param {string} message - The error text.
 */
function showError(id, message) {
  const el = document.getElementById(id);
  if (el) el.textContent = message;
}

/**
 * Clears an error message element.
 * @param {string} id - The ID of the error display element.
 */
function clearError(id) {
  const el = document.getElementById(id);
  if (el) el.textContent = '';
}

/* ---- Table Helpers ---- */

/**
 * Displays an error message row inside a table body.
 * @param {string} tbodyId  - ID of the <tbody> element.
 * @param {number} colspan  - Number of columns to span.
 * @param {string} message  - Error message to display.
 */
function showTableError(tbodyId, colspan, message) {
  const el = document.getElementById(tbodyId);
  if (el) {
    el.innerHTML = `<tr><td colspan="${colspan}" class="text-center text-muted">${escHtml(message)}</td></tr>`;
  }
}

/* ---- Security: HTML Escaping ---- */

/**
 * Escapes HTML special characters to prevent XSS when inserting
 * user-supplied data into innerHTML.
 * @param {string} str - The string to escape.
 * @returns {string} - The escaped string.
 */
function escHtml(str) {
  if (str === null || str === undefined) return '';
  return String(str)
    .replace(/&/g,  '&amp;')
    .replace(/</g,  '&lt;')
    .replace(/>/g,  '&gt;')
    .replace(/"/g,  '&quot;')
    .replace(/'/g,  '&#039;');
}

/* ---- API Fetch Wrapper ---- */

/**
 * A thin wrapper around fetch that automatically sets JSON headers
 * and parses the response body.
 * @param {string} url - Endpoint URL.
 * @param {object} [options] - Standard fetch options (method, body, etc.)
 * @returns {Promise<{ok: boolean, data: any}>}
 */
async function api(url, options = {}) {
  const defaults = {
    headers: { 'Content-Type': 'application/json' },
  };
  const response = await fetch(url, Object.assign(defaults, options));
  const data     = await response.json();
  return { ok: response.ok, data };
}
