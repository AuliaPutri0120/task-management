// Escape teks dari pengguna sebelum disisipkan ke HTML (mencegah XSS)
function escapeHtml(str) {
  const div = document.createElement("div");
  div.textContent = str == null ? "" : String(str);
  return div.innerHTML;
}

function formatDate(value) {
  if (!value) return "-";
  const d = new Date(value + "T00:00:00");
  return d.toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" });
}

function greeting() {
  const h = new Date().getHours();
  if (h < 11) return { text: "Selamat pagi", icon: "🌤️" };
  if (h < 15) return { text: "Selamat siang", icon: "☀️" };
  if (h < 18) return { text: "Selamat sore", icon: "🌇" };
  return { text: "Selamat malam", icon: "🌙" };
}

// Logo kucing lucu (SVG)
const MASCOT_SVG =
  '<svg viewBox="0 0 48 48" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">' +
  '<path d="M7 20 L11 4 L23 12 Z" fill="#fff"/>' +
  '<path d="M41 20 L37 4 L25 12 Z" fill="#fff"/>' +
  '<path d="M12 17 L13.5 9 L19 12.5 Z" fill="#fbb6d6"/>' +
  '<path d="M36 17 L34.5 9 L29 12.5 Z" fill="#fbb6d6"/>' +
  '<ellipse cx="24" cy="29" rx="19" ry="16" fill="#fff"/>' +
  '<circle cx="17" cy="27" r="2.6" fill="#3b3358"/>' +
  '<circle cx="31" cy="27" r="2.6" fill="#3b3358"/>' +
  '<ellipse cx="11.5" cy="33" rx="3.4" ry="2.2" fill="#fde68a"/>' +
  '<ellipse cx="36.5" cy="33" rx="3.4" ry="2.2" fill="#fde68a"/>' +
  '<path d="M21 33 Q24 36.5 27 33" stroke="#3b3358" stroke-width="2" fill="none" stroke-linecap="round"/>' +
  "</svg>";

function storageGet(key) {
  try { return localStorage.getItem(key); } catch (e) { return null; }
}
function storageSet(key, value) {
  try { localStorage.setItem(key, value); } catch (e) { /* abaikan */ }
}

function renderNav(active) {
  const user = Auth.user();
  const isAdmin = user.role === "ADMIN";

  const items = isAdmin
    ? [
        { href: "admin-dashboard.html", label: "Dashboard", icon: "📊", key: "admin-dashboard", color: "blue" },
        { href: "admin-users.html", label: "Kelola User", icon: "👥", key: "admin-users", color: "pink" },
        { href: "admin-tasks.html", label: "Monitoring Task", icon: "📋", key: "admin-tasks", color: "yellow" },
      ]
    : [
        { href: "dashboard.html", label: "Dashboard", icon: "🏡", key: "dashboard", color: "blue" },
        { href: "tasks.html", label: "Task", icon: "✅", key: "tasks", color: "pink" },
        { href: "categories.html", label: "Kategori", icon: "🏷️", key: "categories", color: "yellow" },
      ];

  const g = greeting();
  const firstName = escapeHtml((user.name || "").trim().split(" ")[0] || "kamu");
  const today = new Date().toLocaleDateString("id-ID", {
    weekday: "long", day: "numeric", month: "short", year: "numeric",
  });
  const initial = escapeHtml((user.name || "?").trim().charAt(0).toUpperCase());
  const homeHref = items[0].href;

  const nav = document.getElementById("nav");
  nav.className = "sidebar";
  nav.innerHTML =
    '<div class="sb-head">' +
      '<a class="sb-logo" href="' + homeHref + '" title="Task Management">' +
        '<span class="sb-mascot">' + MASCOT_SVG + "</span>" +
        '<span class="sb-brand"><strong>Task Management</strong><small>Kelola tugasmu ✨</small></span>' +
      "</a>" +
      '<button class="sb-toggle" id="sb-toggle" type="button" aria-label="Kecilkan atau besarkan menu" title="Kecilkan / besarkan menu">‹</button>' +
    "</div>" +
    '<div class="sb-greet" title="' + g.text + ', ' + firstName + '">' +
      '<span class="sb-greet-icon">' + g.icon + "</span>" +
      '<div class="sb-greet-body">' +
        '<div class="sb-greet-text">' + g.text + ", " + firstName + "!</div>" +
        '<div class="sb-date">' + today + "</div>" +
      "</div>" +
    "</div>" +
    '<nav class="sb-menu">' +
      items
        .map(
          (i) =>
            '<a class="sb-link c-' + i.color + (i.key === active ? " active" : "") + '" href="' + i.href +
            '" title="' + i.label + '"><span class="sb-ico">' + i.icon +
            '</span><span class="sb-label">' + i.label + "</span></a>"
        )
        .join("") +
    "</nav>" +
    '<div class="sb-foot">' +
      '<div class="sb-user" title="' + escapeHtml(user.name) + '">' +
        '<span class="avatar">' + initial + "</span>" +
        '<div class="sb-user-info">' +
          '<div class="sb-user-name">' + escapeHtml(user.name) + "</div>" +
          '<span class="role-chip">' + user.role + "</span>" +
        "</div>" +
      "</div>" +
      '<button class="sb-logout" id="btn-logout" type="button" title="Keluar">' +
        '<span class="sb-ico">🚪</span><span class="sb-label">Keluar</span>' +
      "</button>" +
    "</div>";

  document.body.classList.add("has-sidebar");

  // Topbar + lapisan gelap untuk layar kecil
  const bar = document.createElement("div");
  bar.className = "topbar";
  bar.innerHTML =
    '<button class="topbar-btn" id="btn-menu" type="button" aria-label="Buka menu">☰</button>' +
    '<span class="topbar-brand">🐱 Task Management</span>';
  const overlay = document.createElement("div");
  overlay.className = "sb-overlay";
  nav.insertAdjacentElement("afterend", bar);
  bar.insertAdjacentElement("afterend", overlay);

  const isMobile = () => window.matchMedia("(max-width: 900px)").matches;
  const closeDrawer = () => document.body.classList.remove("sidebar-open");

  // Ingat kondisi sidebar (besar / kecil) di desktop
  if (storageGet("sidebar-collapsed") === "1") {
    document.body.classList.add("sidebar-collapsed");
  }

  document.getElementById("sb-toggle").addEventListener("click", () => {
    if (isMobile()) {
      closeDrawer();
      return;
    }
    const collapsed = document.body.classList.toggle("sidebar-collapsed");
    storageSet("sidebar-collapsed", collapsed ? "1" : "0");
  });

  document.getElementById("btn-menu").addEventListener("click", () => {
    document.body.classList.add("sidebar-open");
  });
  overlay.addEventListener("click", closeDrawer);
  nav.querySelectorAll(".sb-link").forEach((a) => a.addEventListener("click", closeDrawer));
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") closeDrawer();
  });

  // Keluar: minta konfirmasi dulu supaya tidak ter-logout karena kepencet
  document.getElementById("btn-logout").addEventListener("click", async () => {
    const ok = await confirmDialog({
      title: "Yakin mau keluar?",
      message: "Kamu akan keluar dari akun ini dan perlu login lagi untuk masuk.",
      confirmText: "Ya, keluar",
      cancelText: "Tetap di sini",
      icon: "👋",
    });
    if (ok) Auth.logout();
  });
}

// Dialog konfirmasi buatan sendiri (pengganti confirm() bawaan browser).
// Dipakai dengan: const ok = await confirmDialog({ ... });
function confirmDialog(options) {
  const o = Object.assign(
    { title: "Yakin?", message: "", confirmText: "Ya", cancelText: "Batal", icon: "🐱", danger: false },
    options || {}
  );

  return new Promise((resolve) => {
    const backdrop = document.createElement("div");
    backdrop.className = "confirm-backdrop";
    backdrop.innerHTML =
      '<div class="confirm-box" role="alertdialog" aria-modal="true" aria-labelledby="confirm-title" aria-describedby="confirm-msg">' +
        '<div class="confirm-icon' + (o.danger ? " danger" : "") + '">' + escapeHtml(o.icon) + "</div>" +
        '<h3 id="confirm-title">' + escapeHtml(o.title) + "</h3>" +
        '<p id="confirm-msg">' + escapeHtml(o.message).replace(/\n/g, "<br>") + "</p>" +
        '<div class="confirm-actions">' +
          '<button type="button" class="btn btn-light" data-role="cancel">' + escapeHtml(o.cancelText) + "</button>" +
          '<button type="button" class="btn' + (o.danger ? " btn-danger" : "") + '" data-role="ok">' + escapeHtml(o.confirmText) + "</button>" +
        "</div>" +
      "</div>";

    const previouslyFocused = document.activeElement;
    let done = false;

    function close(result) {
      if (done) return;
      done = true;
      document.removeEventListener("keydown", onKey);
      backdrop.classList.add("closing");
      setTimeout(() => {
        backdrop.remove();
        if (previouslyFocused && previouslyFocused.focus) previouslyFocused.focus();
        resolve(result);
      }, 140);
    }

    function onKey(e) {
      if (e.key === "Escape") {
        close(false);
        return;
      }
      // Fokus keyboard tetap di dalam dialog
      if (e.key === "Tab") {
        const btns = backdrop.querySelectorAll("button");
        const first = btns[0];
        const last = btns[btns.length - 1];
        if (e.shiftKey && document.activeElement === first) {
          e.preventDefault();
          last.focus();
        } else if (!e.shiftKey && document.activeElement === last) {
          e.preventDefault();
          first.focus();
        }
      }
    }

    backdrop.addEventListener("click", (e) => {
      if (e.target === backdrop) {
        close(false);
        return;
      }
      const btn = e.target.closest("button[data-role]");
      if (btn) close(btn.dataset.role === "ok");
    });

    document.addEventListener("keydown", onKey);
    document.body.appendChild(backdrop);

   
    backdrop.querySelector(o.danger ? '[data-role="cancel"]' : '[data-role="ok"]').focus();
  });
}