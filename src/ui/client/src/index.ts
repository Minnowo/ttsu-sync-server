type Route = "login" | "dashboard";

function getRoute(): Route {
    switch (window.location.hash) {
        case "#/dashboard":
            return "dashboard";
        default:
            return "login";
    }
}

async function apiLogin(username: string, password: string): Promise<void> {

    const body = new FormData();
    body.append("username", username);
    body.append("password", password);
    const res = await fetch("/login", { method: "POST", body });
    if (!res.ok) throw new Error("invalid credentials");
}

async function apiCreateKey(): Promise<string> {
    const res = await fetch("/user/key", { method: "POST" });
    if (res.status === 401) {
        window.location.hash = "#/login";
        throw new Error("not authenticated");
    }
    if (!res.ok) throw new Error("failed to generate key");
    const json = (await res.json()) as { token: string };
    return json.token;
}

function renderLogin(app: HTMLElement): void {
    app.innerHTML = `
    <div class="flex min-h-screen items-center justify-center">
      <div class="w-full max-w-sm space-y-6 rounded-xl bg-white p-8 shadow">
        <h1 class="text-2xl font-bold text-gray-800">Sign in</h1>
        <form id="login-form" class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1" for="username">Username</label>
            <input id="username" name="username" type="text" required autocomplete="username"
              class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1" for="password">Password</label>
            <input id="password" name="password" type="password" required autocomplete="current-password"
              class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500" />
          </div>
          <p id="login-error" class="hidden text-sm text-red-600"></p>
          <button type="submit"
            class="w-full rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white hover:bg-blue-700 disabled:opacity-50">
            Sign in
          </button>
        </form>
      </div>
    </div>
  `;

    const form = app.querySelector<HTMLFormElement>("#login-form")!;
    const errorEl = app.querySelector<HTMLParagraphElement>("#login-error")!;
    const btn = form.querySelector<HTMLButtonElement>("button[type=submit]")!;

    form.addEventListener("submit", async (e) => {
        e.preventDefault();
        const username = app.querySelector<HTMLInputElement>("#username")!.value;
        const password = app.querySelector<HTMLInputElement>("#password")!.value;

        errorEl.classList.add("hidden");
        btn.disabled = true;

        try {
            await apiLogin(username, password);
            window.location.hash = "#/dashboard";
        } catch {
            errorEl.textContent = "Invalid username or password.";
            errorEl.classList.remove("hidden");
        } finally {
            btn.disabled = false;
        }
    });
}

function renderDashboard(app: HTMLElement): void {
    app.innerHTML = `
    <div class="flex min-h-screen items-center justify-center">
      <div class="w-full max-w-sm space-y-6 rounded-xl bg-white p-8 shadow">
        <h1 class="text-2xl font-bold text-gray-800">API Keys</h1>
        <p class="text-sm text-gray-500">Generate a new API key to authenticate with the sync API.</p>
        <button id="generate-btn"
          class="w-full rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white hover:bg-blue-700 disabled:opacity-50">
          Generate API Key
        </button>
        <div id="key-result" class="hidden space-y-2">
          <p class="text-sm font-medium text-gray-700">Your new key (shown once):</p>
          <div class="flex items-center gap-2">
            <code id="key-value" class="flex-1 break-all rounded-md bg-gray-100 p-3 text-xs font-mono text-gray-800"></code>
            <button id="copy-btn" class="shrink-0 rounded-md border border-gray-300 px-3 py-2 text-xs hover:bg-gray-50">
              Copy
            </button>
          </div>
        </div>
        <p id="key-error" class="hidden text-sm text-red-600"></p>
      </div>
    </div>
  `;

    const generateBtn = app.querySelector<HTMLButtonElement>("#generate-btn")!;
    const resultEl = app.querySelector<HTMLElement>("#key-result")!;
    const keyEl = app.querySelector<HTMLElement>("#key-value")!;
    const copyBtn = app.querySelector<HTMLButtonElement>("#copy-btn")!;
    const errorEl = app.querySelector<HTMLParagraphElement>("#key-error")!;

    generateBtn.addEventListener("click", async () => {
        errorEl.classList.add("hidden");
        resultEl.classList.add("hidden");
        generateBtn.disabled = true;

        try {
            const token = await apiCreateKey();
            keyEl.textContent = token;
            resultEl.classList.remove("hidden");
        } catch (err) {
            if ((err as Error).message !== "not authenticated") {
                errorEl.textContent = "Failed to generate key. Please try again.";
                errorEl.classList.remove("hidden");
            }
        } finally {
            generateBtn.disabled = false;
        }
    });

    copyBtn.addEventListener("click", () => {
        void navigator.clipboard.writeText(keyEl.textContent ?? "");
        copyBtn.textContent = "Copied!";
        setTimeout(() => {
            copyBtn.textContent = "Copy";
        }, 2000);
    });
}

function render(): void {
    const app = document.querySelector<HTMLElement>("#app")!;
    switch (getRoute()) {
        case "login":
            renderLogin(app);
            break;
        case "dashboard":
            renderDashboard(app);
            break;
    }
}

window.addEventListener("hashchange", render);
window.addEventListener("DOMContentLoaded", render);
