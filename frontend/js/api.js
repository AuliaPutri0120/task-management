const API_URL = "http://localhost:8080/api/v1";

const Auth = {
  save(token, user) {
    localStorage.setItem("token", token);
    localStorage.setItem("user", JSON.stringify(user));
  },
  token() {
    return localStorage.getItem("token");
  },
  user() {
    try {
      return JSON.parse(localStorage.getItem("user"));
    } catch (e) {
      return null;
    }
  },
  clear() {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
  },
  logout() {
    this.clear();
    window.location.href = "login.html";
  },
};

function redirectByRole(role) {
  window.location.href = role === "ADMIN" ? "admin-dashboard.html" : "dashboard.html";
}

function requireRole(role) {
  const user = Auth.user();
  if (!Auth.token() || !user) {
    window.location.href = "login.html";
    return false;
  }
  if (role && user.role !== role) {
    redirectByRole(user.role);
    return false;
  }
  return true;
}
async function api(path, options = {}) {
  const headers = { "Content-Type": "application/json" };
  const useAuth = options.auth !== false;
  const token = Auth.token();
  if (useAuth && token) {
    headers["Authorization"] = "Bearer " + token;
  }

  let res;
  try {
    res = await fetch(API_URL + path, {
      method: options.method || "GET",
      headers: headers,
      body: options.body ? JSON.stringify(options.body) : undefined,
    });
  } catch (e) {
    throw { status: 0, message: "Tidak bisa terhubung ke server. Pastikan backend sudah jalan." };
  }

  let data = null;
  try {
    data = await res.json();
  } catch (e) {
    data = null;
  }

  if (res.status === 401 && useAuth && token) {
    Auth.clear();
    window.location.href = "login.html";
    throw { status: 401, message: "Sesi habis, silakan login lagi." };
  }

  if (!res.ok) {
    const message = (data && data.error) || "Terjadi kesalahan (" + res.status + ")";
    throw { status: res.status, message: message };
  }

  return data;
}

function showAlert(el, message, type) {
  el.textContent = message;
  el.className = "alert alert-" + (type || "error");
}

function hideAlert(el) {
  el.className = "alert hidden";
}