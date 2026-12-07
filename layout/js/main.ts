import mediumZoom from 'medium-zoom';

function initializeStickyNav() {
  const navs = document.querySelectorAll('.home-nav, .about-nav, .post-nav-hero');

  if (navs.length === 0) return;

  const updateScrolled = () => {
    const isScrolled = window.scrollY > 10;
    navs.forEach(nav => {
      if (isScrolled) {
        nav.classList.add('scrolled');
      } else {
        nav.classList.remove('scrolled');
      }
    });
  };

  window.addEventListener('scroll', updateScrolled, { passive: true });
  updateScrolled();
}

function normalizePath(pathname: string): string {
  return pathname.replace(/\.html$/, '').replace(/\/+$/, '') || '/';
}

function initializeBackLink(): void {
  const backLinks = document.querySelectorAll<HTMLAnchorElement>('#back');

  backLinks.forEach(link => {
    link.addEventListener('click', (event) => {
      if (
        event.defaultPrevented ||
        event.button !== 0 ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      ) {
        return;
      }

      if (!document.referrer || window.history.length <= 1) return;

      try {
        const referrerUrl = new URL(document.referrer);
        const targetUrl = new URL(link.href, window.location.origin);
        if (
          referrerUrl.origin === window.location.origin &&
          normalizePath(referrerUrl.pathname) === normalizePath(targetUrl.pathname)
        ) {
          event.preventDefault();
          history.back();
        }
      } catch {
        // Fallback to native <a href> navigation when referrer parsing fails.
      }
    });
  });
}

function getTargetElementByHash(hash: string): HTMLElement | null {
  if (!hash.startsWith('#') || hash.length < 2) return null;

  const rawId = hash.slice(1);
  let decodedId: string;
  try {
    decodedId = decodeURIComponent(rawId);
  } catch {
    decodedId = rawId;
  }

  return document.getElementById(decodedId) || document.getElementById(rawId);
}

function initializeAnchorScroll(): void {
  const anchorLinks = document.querySelectorAll<HTMLAnchorElement>('.markdown-body a[href^="#"]');

  anchorLinks.forEach(link => {
    link.addEventListener('click', (event) => {
      if (
        event.defaultPrevented ||
        event.button !== 0 ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      ) {
        return;
      }

      const href = link.getAttribute('href');
      if (!href || href === '#') return;

      const target = getTargetElementByHash(href);
      if (!target) return;

      event.preventDefault();
      if (window.location.hash !== href) {
        history.replaceState(null, '', href);
      }
      target.scrollIntoView();
    });
  });
}

function initializeMediumZoom(): void {
  const zoom = mediumZoom('.markdown-body img', {
    background: 'var(--bg-page)',
  });

  const navs = document.querySelectorAll<HTMLElement>('.post-nav, .home-nav, .about-nav');
  let revealTimerId: number | null = null;

  const clearReveal = () => {
    if (revealTimerId !== null) {
      window.clearTimeout(revealTimerId);
      revealTimerId = null;
    }
    navs.forEach(nav => nav.classList.remove('nav-zoom-reveal'));
  };

  zoom.on('open', () => {
    clearReveal();
  });

  zoom.on('opened', () => {
    navs.forEach(nav => nav.classList.add('nav-zoom-hidden'));
  });

  zoom.on('closed', () => {
    navs.forEach(nav => {
      nav.classList.add('nav-zoom-reveal');
      nav.classList.remove('nav-zoom-hidden');
    });
    if (revealTimerId !== null) {
      window.clearTimeout(revealTimerId);
    }
    revealTimerId = window.setTimeout(clearReveal, 250);
  });
}

document.addEventListener('DOMContentLoaded', () => {
    initializeStickyNav();
    initializeBackLink();
    initializeAnchorScroll();
    initializeMediumZoom();
});
