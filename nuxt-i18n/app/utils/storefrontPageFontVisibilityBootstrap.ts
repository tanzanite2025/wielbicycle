export const storefrontPageFontLoadingStyle = `
html[data-storefront-page-fonts-pending] body > :not(#storefront-page-font-status) {
  opacity: 0 !important;
  visibility: hidden !important;
  pointer-events: none !important;
}
#storefront-page-font-status { display: none; }
html[data-storefront-page-fonts-pending] #storefront-page-font-status {
  position: fixed;
  inset: 0;
  z-index: 2147483647;
  display: grid;
  place-items: center;
  color: #047857;
}
#storefront-page-font-status > * { grid-area: 1 / 1; }
#storefront-page-font-status > [role='status'],
#storefront-page-font-status > button::before {
  width: 1.25rem;
  height: 1.25rem;
  border: 2px solid currentColor;
  border-right-color: transparent;
  border-radius: 50%;
}
#storefront-page-font-status > [role='status'] { animation: storefront-font-loading-spin 0.8s linear infinite; }
#storefront-page-font-status > button {
  position: relative;
  width: 3rem;
  height: 3rem;
  display: grid;
  place-items: center;
  border: 1px solid currentColor;
  border-radius: 50%;
  background: white;
  color: inherit;
  cursor: pointer;
}
#storefront-page-font-status > button::before { content: ''; }
#storefront-page-font-status > button::after {
  position: absolute;
  top: 0.9rem;
  right: 0.8rem;
  border: 0.25rem solid transparent;
  border-top-color: currentColor;
  content: '';
}
html[data-storefront-page-fonts-pending='loading'] #storefront-page-font-status > button,
html[data-storefront-page-fonts-pending='retry'] #storefront-page-font-status > [role='status'] { display: none; }
@keyframes storefront-font-loading-spin { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) {
  #storefront-page-font-status > [role='status'] { animation: none; }
}
`

// Runs in the document head before the parser reaches the storefront body.
export const storefrontPageFontVisibilityBootstrapScript = `(() => {
  const fonts = document.fonts;
  if (!fonts) return;

  const root = document.documentElement;
  const pendingAttribute = 'data-storefront-page-fonts-pending';
  let laterFontLoadTimer;
  let fontRecoveryTimer;
  root.setAttribute(pendingAttribute, 'loading');

  function installFontLoadingStatus() {
    const status = document.createElement('div');
    status.id = 'storefront-page-font-status';

    const loading = document.createElement('div');
    loading.setAttribute('role', 'status');
    loading.setAttribute('aria-label', root.dataset.storefrontFontLoadingLabel || 'Loading');

    const retry = document.createElement('button');
    retry.type = 'button';
    retry.setAttribute('aria-label', root.dataset.storefrontFontRetryLabel || 'Retry');
    retry.addEventListener('click', () => window.location.reload());

    status.append(loading, retry);
    document.body.append(status);
  }

  function revealFontRetryIfPageIsStillWaiting() {
    clearTimeout(fontRecoveryTimer);
    fontRecoveryTimer = setTimeout(() => {
      if (root.hasAttribute(pendingAttribute)) root.setAttribute(pendingAttribute, 'retry');
    }, 15000);
  }

  function revealStorefrontAfterFontsLoad() {
    if (!document.body || document.readyState === 'loading') return;

    // Force the first layout before reading fonts.ready so all used faces
    // are requested, including Unicode shards outside the preloads.
    document.body.getBoundingClientRect();
    void fonts.ready.then(() => {
      if (fonts.status === 'loading') return;
      const storefrontFonts = Array.from(fonts).filter(face => face.family.replace(/^["']|["']$/g, '').startsWith('MapleUI'));
      if (storefrontFonts.some(face => face.status === 'error')) {
        root.setAttribute(pendingAttribute, 'retry');
        return;
      }
      if (!storefrontFonts.some(face => face.status === 'loaded')) return;
      clearTimeout(laterFontLoadTimer);
      clearTimeout(fontRecoveryTimer);
      root.removeAttribute(pendingAttribute);
    });
  }

  fonts.addEventListener('loading', () => {
    // A cached or fast face can use the existing font-display block window.
    // Hide before the browser can paint a fallback during a slow route change.
    clearTimeout(laterFontLoadTimer);
    laterFontLoadTimer = setTimeout(() => {
      if (fonts.status !== 'loading' || root.hasAttribute(pendingAttribute)) return;
      root.setAttribute(pendingAttribute, 'loading');
      revealFontRetryIfPageIsStillWaiting();
    }, 1000);
  });
  fonts.addEventListener('loadingdone', revealStorefrontAfterFontsLoad);
  fonts.addEventListener('loadingerror', revealStorefrontAfterFontsLoad);
  function startStorefrontFontVisibilityGate() {
    installFontLoadingStatus();
    revealFontRetryIfPageIsStillWaiting();
    revealStorefrontAfterFontsLoad();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', startStorefrontFontVisibilityGate, { once: true });
  } else {
    startStorefrontFontVisibilityGate();
  }
})();`
