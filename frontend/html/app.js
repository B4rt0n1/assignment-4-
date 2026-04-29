const API = {
  auth: {
    signup: '/api/auth/signup',
    login: '/api/auth/login',
  },
  products: '/api/products',
  orders: '/api/orders',
  user: (id) => `/api/users/${id}`,
  chat: '/api/chat/messages',
};

// ---- Auth helpers ----
function getToken() {
  return localStorage.getItem('token');
}

function setToken(token) {
  localStorage.setItem('token', token);
  document.getElementById('auth-status').textContent = 'Logged in';
  document.getElementById('auth-forms').classList.add('hidden');
  document.getElementById('main-app').classList.remove('hidden');
  // load user profile on login
  loadProfile();
}

function clearToken() {
  localStorage.removeItem('token');
  document.getElementById('auth-status').textContent = 'Not logged in';
  document.getElementById('auth-forms').classList.remove('hidden');
  document.getElementById('main-app').classList.add('hidden');
}

// ---- API calls ----
async function api(url, method = 'GET', body = null) {
  const headers = { 'Content-Type': 'application/json' };
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const options = { method, headers };
  if (body) options.body = JSON.stringify(body);

  const response = await fetch(url, options);
  if (response.status === 401) {
    clearToken();
    throw new Error('Unauthorized – please login again');
  }
  const data = await response.json().catch(() => null);
  if (!response.ok) {
    const msg = data?.error || response.statusText;
    throw new Error(msg);
  }
  return data;
}

// ---- Auth functions ----
async function signup() {
  const username = document.getElementById('signup-username').value.trim();
  const password = document.getElementById('signup-password').value;
  if (!username || !password) {
    alert('Fill both fields');
    return;
  }
  try {
    await api(API.auth.signup, 'POST', { username, password });
    alert('Signup successful – you can now login');
  } catch (err) {
    alert('Signup error: ' + err.message);
  }
}

async function login() {
  const username = document.getElementById('login-username').value.trim();
  const password = document.getElementById('login-password').value;
  if (!username || !password) {
    alert('Fill both fields');
    return;
  }
  try {
    const data = await api(API.auth.login, 'POST', { username, password });
    if (data.token) {
      setToken(data.token);
    } else {
      alert('Login failed');
    }
  } catch (err) {
    alert('Login error: ' + err.message);
  }
}

// Check if already logged in on page load
(function () {
  const token = getToken();
  if (token) {
    document.getElementById('auth-status').textContent = 'Logged in';
    document.getElementById('auth-forms').classList.add('hidden');
    document.getElementById('main-app').classList.remove('hidden');
    loadProfile();
  }
})();

// ---- Products ----
async function loadProducts() {
  try {
    const products = await api(API.products);
    const list = document.getElementById('product-list');
    list.innerHTML = products.map(p => 
      `<li>ID: ${p.id} – ${p.name} – $${p.price} (stock: ${p.stock})</li>`
    ).join('');
  } catch (err) {
    alert('Failed to load products: ' + err.message);
  }
}

// ---- Orders ----
async function placeOrder() {
  const productId = parseInt(document.getElementById('order-product-id').value);
  const quantity = parseInt(document.getElementById('order-quantity').value);
  if (!productId || !quantity) {
    alert('Enter product ID and quantity');
    return;
  }
  try {
    const result = await api(API.orders, 'POST', {
      user_id: 0, // placeholder; our order service may ignore or we can decode token on server (improvement)
      product_id: productId,
      quantity: quantity,
    });
    document.getElementById('order-result').textContent = 
      `Order placed! Total: $${result.total}`;
  } catch (err) {
    document.getElementById('order-result').textContent = 'Error: ' + err.message;
  }
}

// ---- Profile ----
async function loadProfile() {
  try {
    // Assuming user ID is embedded in token – we could parse JWT but for simplicity we’ll hardcode a user ID fetch from token
    // Here we’ll just get profile of user 1 as a demo – in reality decode token
    // For demo, we read the token to extract user_id (simple base64 decode)
    const token = getToken();
    if (!token) return;
    const payload = JSON.parse(atob(token.split('.')[1]));
    const userId = payload.user_id;
    const profile = await api(API.user(userId));
    document.getElementById('profile-name').value = profile.full_name || '';
    document.getElementById('profile-email').value = profile.email || '';
    document.getElementById('profile-address').value = profile.address || '';
  } catch (err) {
    console.error('Failed to load profile', err);
  }
}

async function updateProfile() {
  try {
    const token = getToken();
    if (!token) return;
    const payload = JSON.parse(atob(token.split('.')[1]));
    const userId = payload.user_id;
    const fullName = document.getElementById('profile-name').value;
    const email = document.getElementById('profile-email').value;
    const address = document.getElementById('profile-address').value;
    await api(API.user(userId), 'PUT', { full_name: fullName, email, address });
    document.getElementById('profile-status').textContent = 'Profile updated';
  } catch (err) {
    document.getElementById('profile-status').textContent = 'Error: ' + err.message;
  }
}

// ---- Chat ----
async function loadChat() {
  const withId = parseInt(document.getElementById('chat-with').value);
  if (!withId) {
    alert('Enter a user ID to chat with');
    return;
  }
  try {
    const messages = await api(`${API.chat}?with=${withId}`);
    const msgDiv = document.getElementById('chat-messages');
    msgDiv.innerHTML = messages.map(m => 
      `<div class="msg"><b>${m.from === withId ? 'Other' : 'You'}:</b> ${m.content} <small>(${m.created_at})</small></div>`
    ).join('');
  } catch (err) {
    alert('Chat load error: ' + err.message);
  }
}

async function sendMessage() {
  const withId = parseInt(document.getElementById('chat-with').value);
  const content = document.getElementById('chat-input').value.trim();
  if (!withId || !content) {
    alert('Fill the user ID and message');
    return;
  }
  try {
    await api(API.chat, 'POST', {
      to_user_id: withId,
      content: content,
    });
    document.getElementById('chat-input').value = '';
    loadChat(); // refresh
  } catch (err) {
    alert('Send error: ' + err.message);
  }
}