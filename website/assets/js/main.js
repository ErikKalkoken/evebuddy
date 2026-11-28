// Mobile menu toggle.
const menuToggle = document.getElementById("menuToggle");
if (menuToggle) {
  menuToggle.addEventListener("click", () => {
    const open = document.getElementById("navLinks").classList.toggle("open");
    menuToggle.setAttribute("aria-expanded", open);
  });
}

// Returns windows, macos, linux or android, or "" when unknown.
function detectPlatform() {
  const ua = navigator.userAgent;
  const p = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || "";
  if (/android/i.test(ua)) return "android"; // before linux: Android UAs contain "Linux"
  if (/iphone|ipad|ipod/i.test(ua)) return "";
  if (/win/i.test(p) || /windows/i.test(ua)) return "windows";
  if (/mac/i.test(p) || /mac os x/i.test(ua)) return "macos";
  if (/linux|x11/i.test(p) || /linux/i.test(ua)) return "linux";
  return "";
}

// Returns the os key used in data/platforms.yaml, or "" when unknown.
function detectOS() {
  const p = detectPlatform();
  return p === "macos" ? "" : p; // Apple Silicon, Intel and iPads look alike, so no pick
}

const os = detectOS();

// Hero: point the main button to the file for this platform.
const hero = document.getElementById("heroDownload");
if (hero && os) {
  const data = JSON.parse(hero.dataset.downloads);
  const d = data.downloads.find((x) => x.os === os);
  if (d) {
    hero.href = d.url;
    hero.querySelector(".os-icon").innerHTML = d.icon;
    document.getElementById("heroLabel").textContent = hero.dataset.labelPlatform.replace("{platform}", d.title);
    const meta = [data.version && `Version ${data.version}`, d.size].filter(Boolean).join(" · ");
    if (meta) document.getElementById("heroMeta").textContent = meta;
  }
}

// Page TOC: highlight the entry of the section being read.
const targets = [...document.querySelectorAll(".toc a[href^='#']")]
  .map((a) => [a, document.getElementById(decodeURIComponent(a.hash.slice(1)))])
  .filter(([, h]) => h);
if (targets.length) {
  const offset = 100; // just below the sticky header (headings use scroll-margin-top: 80px)
  let current = null;
  let pending = false;
  const update = () => {
    pending = false;
    let active = null;
    const atBottom =
      window.scrollY > 0 && window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2;
    if (atBottom) {
      active = targets[targets.length - 1][0]; // a short last section never reaches the top
    } else {
      for (const [a, h] of targets) {
        if (h.getBoundingClientRect().top > offset) break;
        active = a;
      }
    }
    if (active === current) return;
    current?.classList.remove("active");
    active?.classList.add("active");
    current = active;
    // Keep the active entry visible when the TOC itself scrolls (scrollIntoView would move the page too).
    const toc = active?.closest(".toc");
    if (toc && toc.scrollHeight > toc.clientHeight) {
      const a = active.getBoundingClientRect();
      const t = toc.getBoundingClientRect();
      const margin = 24;
      if (a.top < t.top + margin) toc.scrollTop -= t.top + margin - a.top;
      else if (a.bottom > t.bottom - margin) toc.scrollTop += a.bottom - (t.bottom - margin);
    }
  };
  const schedule = () => {
    if (pending) return;
    pending = true;
    requestAnimationFrame(update);
  };
  window.addEventListener("scroll", schedule, { passive: true });
  window.addEventListener("resize", schedule);
  update();
}

// Download page: highlight the card for this platform.
const grid = document.getElementById("dlGrid");
if (grid && os) {
  const card = grid.querySelector(`[data-os="${os}"]`);
  if (card) {
    card.classList.add("recommended");
    card.querySelector(".btn").classList.add("btn-primary");
  }
}

// Install page: platform tabs. The URL hash picks the tab, otherwise the detected platform.
const tabBar = document.querySelector(".tab-bar");
if (tabBar) {
  const tabs = [...tabBar.querySelectorAll("[role=tab]")];
  const panels = tabs.map((t) => document.getElementById(t.getAttribute("aria-controls")));
  const select = (i) => {
    tabs.forEach((t, j) => {
      t.setAttribute("aria-selected", i === j);
      t.tabIndex = i === j ? 0 : -1;
      panels[j].hidden = i !== j;
    });
  };
  const selectAndLink = (i) => {
    select(i);
    history.replaceState(null, "", "#" + panels[i].id); // replaceState doesn't scroll
  };
  // Opens the tab containing the hash target and scrolls to it. Returns false when no tab has it.
  const openHash = () => {
    let el = null;
    try {
      el = location.hash && document.getElementById(decodeURIComponent(location.hash.slice(1)));
    } catch {} // malformed % sequence: treat as no target
    const i = el ? panels.findIndex((p) => p.contains(el)) : -1;
    if (i < 0) return false;
    select(i);
    (el === panels[i] ? tabBar : el).scrollIntoView();
    return true;
  };
  tabs.forEach((t, i) => {
    t.addEventListener("click", () => selectAndLink(i));
    t.addEventListener("keydown", (e) => {
      const step = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
      if (!step) return;
      const n = (i + step + tabs.length) % tabs.length;
      selectAndLink(n);
      tabs[n].focus();
    });
  });
  tabBar.hidden = false;
  if (!openHash()) select(Math.max(panels.findIndex((p) => p.id === detectPlatform()), 0));
  window.addEventListener("hashchange", openHash);
}
