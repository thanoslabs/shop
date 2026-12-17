(() => {
  const cartWindow = document.querySelector("#cart");
  if (!cartWindow) return;
  const key = "wishlist-cart-v1";
  const list = document.querySelector("#cart-items");
  const count = document.querySelector("#cart-count");
  const form = document.querySelector("#checkout-form");
  const status = document.querySelector("#checkout-status");
  const currency = cartWindow.dataset.currency || "USD";
  const money = cents => new Intl.NumberFormat(undefined, { style: "currency", currency }).format(cents / 100);
  let cart = [];
  try { cart = JSON.parse(localStorage.getItem(key) || "[]"); } catch { cart = []; }
  const save = () => localStorage.setItem(key, JSON.stringify(cart));
  const render = () => {
    count.textContent = String(cart.reduce((sum, item) => sum + item.quantity, 0));
    list.replaceChildren();
    if (!cart.length) {
      const empty = document.createElement("p");
      empty.textContent = "Your cart will appear here as you collect wishes.";
      list.append(empty);
      return;
    }
    cart.forEach((item, index) => {
      const row = document.createElement("div");
      row.className = "cart-row";
      const title = document.createElement("strong");
      title.textContent = item.name;
      const desired = document.createElement("small");
      desired.textContent = "desired " + money(item.price);
      const priceLabel = document.createElement("label");
      priceLabel.textContent = "your offer";
      const offer = document.createElement("input");
      offer.type = "number"; offer.min = "0.01"; offer.step = "0.01";
      offer.value = (item.offer / 100).toFixed(2);
      offer.addEventListener("change", () => { item.offer = Math.max(1, Math.round(Number(offer.value) * 100)); save(); });
      const quantityLabel = document.createElement("label");
      quantityLabel.textContent = "quantity";
      const quantity = document.createElement("input");
      quantity.type = "number"; quantity.min = "1"; quantity.max = "50"; quantity.step = "1"; quantity.value = String(item.quantity);
      quantity.addEventListener("change", () => { item.quantity = Math.min(50, Math.max(1, Number(quantity.value) || 1)); save(); render(); });
      const remove = document.createElement("button");
      remove.type = "button"; remove.className = "text-button"; remove.textContent = "remove";
      remove.addEventListener("click", () => { cart.splice(index, 1); save(); render(); });
      row.append(title, desired, priceLabel, offer, quantityLabel, quantity, remove);
      list.append(row);
    });
  };
  document.querySelectorAll(".window-toggle").forEach(button => button.addEventListener("click", () => {
    const win = button.closest(".window");
    const minimized = win.classList.toggle("is-minimized");
    Array.from(win.children).forEach(child => { if (child !== button.parentElement) child.hidden = minimized; });
    button.textContent = minimized ? "+" : "−";
    button.setAttribute("aria-label", minimized ? "Restore window" : "Minimize window");
  }));
  document.querySelectorAll("[data-add-to-cart]").forEach(button => button.addEventListener("click", () => {
    const existing = cart.find(item => item.id === button.dataset.id);
    if (existing) existing.quantity = Math.min(50, existing.quantity + 1);
    else cart.push({ id: button.dataset.id, name: button.dataset.name, price: Number(button.dataset.price), offer: Number(button.dataset.price), quantity: 1 });
    save(); render();
    const sparkle = document.createElement("span"); sparkle.className = "add-sparkle"; sparkle.textContent = "✦"; button.append(sparkle); setTimeout(() => sparkle.remove(), 800);
    cartWindow.scrollIntoView({ behavior: "smooth", block: "center" });
    button.textContent = "added! ♡";
    setTimeout(() => { button.textContent = "add a wish ♡"; }, 1200);
  }));
  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (!cart.length) { status.textContent = "Add a wish to your cart first."; return; }
    const formData = new FormData(form);
    status.textContent = "sending your note…";
    const payload = {
      name: formData.get("name"), contact: formData.get("contact"), note: formData.get("note"),
      company: formData.get("company"),
      items: cart.map(item => ({ product_id: item.id, quantity: item.quantity, proposed_price_cents: item.offer }))
    };
    try {
      const response = await fetch("/api/offers", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(payload) });
      const body = await response.text();
      let result = {}; try { result = JSON.parse(body); } catch {}
      if (!response.ok) throw new Error(result.error || body || "Could not send. Please try again.");
      status.textContent = result.message || "Your offer has been sent. Thank you!";
      cart = []; save(); render(); form.reset();
    } catch (error) {
      status.textContent = error.message || "Could not send. Please try again.";
    }
  });
  document.querySelectorAll("[data-open-model]").forEach(button => button.addEventListener("click", async () => {
    const stage = button.closest("[data-model-url]");
    const poster = stage.querySelector(".model-poster");
    button.disabled = true; button.textContent = "opening model…";
    try {
      if (!customElements.get("model-viewer")) {
        await new Promise((resolve, reject) => {
          const script = document.createElement("script"); script.type = "module";
          script.src = document.body.dataset.modelViewerUrl;
          script.onload = resolve; script.onerror = () => reject(new Error("viewer unavailable"));
          document.head.append(script);
        });
      }
      const viewer = document.createElement("model-viewer");
      viewer.setAttribute("src", stage.dataset.modelUrl); viewer.setAttribute("camera-controls", "");
      viewer.setAttribute("auto-rotate", ""); viewer.setAttribute("loading", "lazy");
      if (stage.dataset.poster) viewer.setAttribute("poster", stage.dataset.poster);
      viewer.setAttribute("aria-label", "Interactive 3D model");
      viewer.addEventListener("error", () => { viewer.remove(); if (poster) poster.hidden = false; button.hidden = false; button.disabled = false; button.textContent = "3D model unavailable"; });
      if (poster) poster.hidden = true;
      stage.append(viewer); button.hidden = true;
    } catch {
      if (poster) poster.hidden = false; button.disabled = false; button.textContent = "3D view unavailable";
    }
  }));
  render();
})();
