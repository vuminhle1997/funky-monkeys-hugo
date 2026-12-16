import { animate, inView, stagger } from "motion";
import { initStageCanvas } from "./stage-canvas";

const CONSENT_KEY = "fm_consent_v1";

function getPrefersReducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function initMotionReveals() {
  const revealEls = document.querySelectorAll("[data-reveal]");
  if (revealEls.length === 0) return;

  if (getPrefersReducedMotion()) {
    revealEls.forEach((el) => {
      el.style.opacity = "1";
      el.style.transform = "none";
    });
    return;
  }

  revealEls.forEach((el) => {
    el.style.opacity = "0";
    el.style.transform = "translateY(18px)";
  });

  inView(
    "[data-reveal]",
    (element) => {
      animate(
        element,
        { opacity: [0, 1], transform: ["translateY(18px)", "translateY(0px)"] },
        { duration: 0.55, easing: [0.22, 1, 0.36, 1] }
      );
    },
    { amount: 0.12 }
  );

  const staggerGroups = document.querySelectorAll("[data-stagger]");
  staggerGroups.forEach((group) => {
    const items = group.querySelectorAll("[data-stagger-item]");
    if (items.length === 0) return;
    items.forEach((item) => {
      item.style.opacity = "0";
      item.style.transform = "translateY(16px)";
    });
    inView(
      group,
      () => {
        animate(
          items,
          { opacity: [0, 1], transform: ["translateY(16px)", "translateY(0px)"] },
          { duration: 0.45, delay: stagger(0.06), easing: [0.22, 1, 0.36, 1] }
        );
      },
      { amount: 0.1 }
    );
  });
}

function initMobileDrawer() {
  const openBtn = document.querySelector("[data-drawer-open]");
  const drawer = document.querySelector("[data-mobile-drawer]");
  const closeBtns = document.querySelectorAll("[data-drawer-close]");
  if (!openBtn || !drawer) return;

  let lastFocused = null;

  const getFocusable = () =>
    Array.from(
      drawer.querySelectorAll('a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])')
    );

  const open = () => {
    lastFocused = document.activeElement;
    drawer.classList.remove("hidden");
    drawer.setAttribute("aria-hidden", "false");
    openBtn.setAttribute("aria-expanded", "true");
    document.body.style.overflow = "hidden";
    const first = getFocusable()[0];
    if (first) first.focus();
  };

  const close = () => {
    drawer.classList.add("hidden");
    drawer.setAttribute("aria-hidden", "true");
    openBtn.setAttribute("aria-expanded", "false");
    document.body.style.overflow = "";
    if (lastFocused instanceof HTMLElement) lastFocused.focus();
  };

  openBtn.addEventListener("click", open);
  closeBtns.forEach((btn) => btn.addEventListener("click", close));

  drawer.addEventListener("keydown", (ev) => {
    if (ev.key === "Escape") {
      ev.preventDefault();
      close();
      return;
    }
    if (ev.key === "Tab") {
      const focusable = getFocusable();
      if (focusable.length === 0) return;
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (ev.shiftKey && document.activeElement === first) {
        ev.preventDefault();
        last.focus();
      } else if (!ev.shiftKey && document.activeElement === last) {
        ev.preventDefault();
        first.focus();
      }
    }
  });
}

function initTwoClickVideos() {
  const buttons = document.querySelectorAll("[data-video-trigger]");
  buttons.forEach((btn) => {
    btn.addEventListener("click", () => {
      const wrapper = btn.closest("[data-video-facade]");
      const youtubeId = wrapper?.getAttribute("data-youtube-id");
      const title = wrapper?.getAttribute("data-video-title") || "Showreel Video";
      if (!wrapper || !youtubeId) return;

      const iframe = document.createElement("iframe");
      iframe.src = `https://www.youtube-nocookie.com/embed/${encodeURIComponent(youtubeId)}?autoplay=1&rel=0`;
      iframe.title = title;
      iframe.className = "h-full w-full border-0";
      iframe.allow =
        "accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture";
      iframe.allowFullscreen = true;

      wrapper.innerHTML = "";
      wrapper.appendChild(iframe);
      trackEvent("video_facade_play", { video_id: youtubeId });
    });
  });
}

function trackEvent(name, params = {}) {
  if (typeof window.gtag === "function") {
    window.gtag("event", name, params);
  }
}

function initConsentManager() {
  const banner = document.querySelector("[data-consent-banner]");
  const acceptBtn = document.querySelector("[data-consent-accept]");
  const declineBtn = document.querySelector("[data-consent-decline]");
  const reopenBtns = document.querySelectorAll("[data-consent-reopen]");
  const gaId = document.documentElement.getAttribute("data-ga4-id")?.trim() || "";

  const loadGA4 = () => {
    if (!gaId || window.__fmGaLoaded) return;
    window.__fmGaLoaded = true;
    window.dataLayer = window.dataLayer || [];
    window.gtag = function gtag() {
      window.dataLayer.push(arguments);
    };
    window.gtag("consent", "default", {
      analytics_storage: "granted",
      ad_storage: "denied",
      ad_user_data: "denied",
      ad_personalization: "denied",
    });
    window.gtag("js", new Date());
    window.gtag("config", gaId, { anonymize_ip: true });

    const script = document.createElement("script");
    script.async = true;
    script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(gaId)}`;
    document.head.appendChild(script);
  };

  let stored;
  try {
    stored = localStorage.getItem(CONSENT_KEY);
  } catch {
    stored = null;
  }

  if (stored === "granted") {
    loadGA4();
  } else if (!stored && banner) {
    banner.classList.remove("hidden");
  }

  acceptBtn?.addEventListener("click", () => {
    try {
      localStorage.setItem(CONSENT_KEY, "granted");
    } catch {}
    banner?.classList.add("hidden");
    loadGA4();
  });

  declineBtn?.addEventListener("click", () => {
    try {
      localStorage.setItem(CONSENT_KEY, "denied");
    } catch {}
    banner?.classList.add("hidden");
  });

  reopenBtns.forEach((btn) => {
    btn.addEventListener("click", () => {
      banner?.classList.remove("hidden");
    });
  });

  document.querySelectorAll("[data-cta-track]").forEach((el) => {
    el.addEventListener("click", () => {
      trackEvent("cta_click", { label: el.getAttribute("data-cta-track") || "cta" });
    });
  });
}

function initBookingForm() {
  const forms = document.querySelectorAll("[data-booking-form]");
  forms.forEach((form) => {
    const statusBox = form.querySelector("[data-form-status]");
    const submitBtn = form.querySelector('button[type="submit"]');
    const defaultBtnLabel = submitBtn?.textContent?.trim() || "";

    const setFieldError = (fieldName, message) => {
      const errorEl = form.querySelector(`[data-error-for="${fieldName}"]`);
      const inputEl = form.querySelector(`[name="${fieldName}"]`);
      if (errorEl) {
        errorEl.textContent = message || "";
        errorEl.classList.toggle("hidden", !message);
      }
      if (inputEl) {
        inputEl.setAttribute("aria-invalid", message ? "true" : "false");
      }
    };

    const clearAllErrors = () => {
      form.querySelectorAll("[data-error-for]").forEach((el) => {
        el.textContent = "";
        el.classList.add("hidden");
      });
      form.querySelectorAll("[aria-invalid]").forEach((el) => el.removeAttribute("aria-invalid"));
      if (statusBox) {
        statusBox.textContent = "";
        statusBox.className = "hidden rounded-xl border p-4 text-sm";
      }
    };

    form.addEventListener("submit", async (ev) => {
      ev.preventDefault();
      clearAllErrors();

      const data = new FormData(form);
      const name = String(data.get("name") || "").trim();
      const email = String(data.get("email") || "").trim();
      const message = String(data.get("message") || "").trim();
      const consent = data.get("privacyConsent") === "on";

      let hasError = false;
      if (name.length < 2) {
        setFieldError("name", form.dataset.errName || "Bitte Namen eingeben.");
        hasError = true;
      }
      if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
        setFieldError("email", form.dataset.errEmail || "Bitte gültige E-Mail-Adresse eingeben.");
        hasError = true;
      }
      if (message.length < 10) {
        setFieldError(
          "message",
          form.dataset.errMessage || "Bitte mindestens 10 Zeichen eingeben."
        );
        hasError = true;
      }
      if (!consent) {
        setFieldError(
          "privacyConsent",
          form.dataset.errConsent || "Bitte Datenschutz akzeptieren."
        );
        hasError = true;
      }

      if (hasError) return;

      const payload = {
        name,
        email,
        phone: String(data.get("phone") || "").trim(),
        eventDate: String(data.get("eventDate") || "").trim(),
        eventLocation: String(data.get("eventLocation") || "").trim(),
        actInterest: String(data.get("actInterest") || "").trim(),
        message,
        privacyConsent: consent,
        lang: form.dataset.lang || "de",
        website: String(data.get("website") || "").trim(),
      };

      if (submitBtn) {
        submitBtn.disabled = true;
        submitBtn.setAttribute("aria-busy", "true");
        submitBtn.textContent = form.dataset.sendingLabel || "Sending...";
      }

      try {
        const res = await fetch("/api/contact", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        });

        if (!res.ok) {
          throw new Error(`HTTP ${res.status}`);
        }

        form.reset();
        if (statusBox) {
          statusBox.textContent = form.dataset.successMsg || "Anfrage gesendet!";
          statusBox.className =
            "rounded-xl border border-stage-emerald/40 bg-stage-emerald/10 p-4 text-sm text-stage-ivory";
        }
        trackEvent("generate_lead", { act_interest: payload.actInterest || "general" });
      } catch {
        if (statusBox) {
          statusBox.textContent = form.dataset.errorMsg || "Übermittlung fehlgeschlagen.";
          statusBox.className =
            "rounded-xl border border-stage-crimson/40 bg-stage-crimson/10 p-4 text-sm text-stage-ivory";
        }
      } finally {
        if (submitBtn) {
          submitBtn.disabled = false;
          submitBtn.removeAttribute("aria-busy");
          submitBtn.textContent = defaultBtnLabel;
        }
      }
    });
  });
}

document.addEventListener("DOMContentLoaded", () => {
  initMotionReveals();
  initMobileDrawer();
  initTwoClickVideos();
  initConsentManager();
  initBookingForm();

  const stageContainer = document.querySelector("[data-stage-canvas]");
  if (stageContainer) {
    const startCanvas = () => initStageCanvas(stageContainer);
    if ("requestIdleCallback" in window) {
      window.requestIdleCallback(startCanvas, { timeout: 1200 });
    } else {
      setTimeout(startCanvas, 150);
    }
  }
});
