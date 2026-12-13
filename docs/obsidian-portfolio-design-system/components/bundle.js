/* @ds-bundle: {"format":4,"namespace":"Obsidian","components":[{"name":"Button"},{"name":"SkipLink"},{"name":"TextInput"},{"name":"NavBar"},{"name":"NavMobilePanel"},{"name":"ThemeSwitch"},{"name":"Hero"},{"name":"Section"},{"name":"SectionEyebrow"},{"name":"PostHeader"},{"name":"ProjectCard"},{"name":"Timeline"},{"name":"TimelineItem"},{"name":"ArticleList"},{"name":"ArticleRow"},{"name":"FaqItem"},{"name":"KeyValueList"},{"name":"PageRail"},{"name":"AskAi"},{"name":"Badge"},{"name":"StatusDot"},{"name":"CodeWindow"},{"name":"InlineCode"},{"name":"Prose"},{"name":"Footer"},{"name":"Icon"}]} */
(function () {
  var R = window.React;
  var h = R.createElement;
  var F = R.Fragment;
  function cx() { return Array.prototype.filter.call(arguments, Boolean).join(' '); }

  /* Icons: 24 grid, 1.5px stroke, currentColor. Brand marks are not drawn here: pass your own node. */
  var P = {
    mail: [['rect', { x: 3, y: 5, width: 18, height: 14, rx: 2 }], ['path', { d: 'M3.5 6.5 12 13l8.5-6.5' }]],
    download: [['path', { d: 'M12 4v11M7 10l5 5 5-5M5 20h14' }]],
    print: [['path', { d: 'M7 9V4h10v5M7 17H5a1 1 0 0 1-1-1v-6a1 1 0 0 1 1-1h14a1 1 0 0 1 1 1v6a1 1 0 0 1-1 1h-2' }], ['rect', { x: 7, y: 14, width: 10, height: 6 }]],
    copy: [['rect', { x: 9, y: 9, width: 11, height: 11, rx: 2 }], ['path', { d: 'M15 9V5a1 1 0 0 0-1-1H5a1 1 0 0 0-1 1v9a1 1 0 0 0 1 1h4' }]],
    globe: [['circle', { cx: 12, cy: 12, r: 9 }], ['path', { d: 'M3 12h18M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9c-2.5-2.6-3.8-5.6-3.8-9S9.5 5.6 12 3z' }]],
    'chevron-down': [['path', { d: 'm6 9 6 6 6-6' }]],
    'arrow-right': [['path', { d: 'M5 12h14M13 6l6 6-6 6' }]],
    'arrow-outward': [['path', { d: 'M7 17 17 7M8 7h9v9' }]],
    monitor: [['rect', { x: 3, y: 4, width: 18, height: 12, rx: 2 }], ['path', { d: 'M8 20h8M12 16v4' }]],
    sun: [['circle', { cx: 12, cy: 12, r: 4 }], ['path', { d: 'M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4' }]],
    moon: [['path', { d: 'M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z' }]],
    menu: [['path', { d: 'M4 7h16M4 12h16M4 17h16' }]],
    close: [['path', { d: 'M6 6l12 12M18 6 6 18' }]]
  };
  function Icon(p) {
    var size = p.size || 16, parts = P[p.name] || [];
    return h('svg', { className: cx('ob-icon', p.className), width: size, height: size, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 24 / size * 1.5, strokeLinecap: 'round', strokeLinejoin: 'round', 'aria-hidden': p.label ? undefined : 'true', role: p.label ? 'img' : undefined, 'aria-label': p.label, focusable: 'false' },
      parts.map(function (q, i) { return h(q[0], Object.assign({ key: i }, q[1])); }));
  }

  function Button(p) {
    var variant = p.variant || 'primary';
    var rest = Object.assign({}, p);
    ['variant', 'icon', 'iconAfter', 'iconOnly', 'pressed', 'children', 'className', 'href'].forEach(function (k) { delete rest[k]; });
    var cls = cx('ob-btn', 'ob-btn-' + variant, p.iconOnly && 'ob-btn-icon', p.pressed && 'is-pressed', p.className);
    var kids = [
      p.icon ? (typeof p.icon === 'string' ? h(Icon, { key: 'i', name: p.icon }) : h(F, { key: 'i' }, p.icon)) : null,
      p.iconOnly ? h('span', { key: 'l', className: 'ob-sr' }, p.children) : h(F, { key: 'l' }, p.children),
      p.iconAfter ? h(Icon, { key: 'a', name: p.iconAfter }) : null
    ];
    if (p.href) return h('a', Object.assign({ className: cls, href: p.href }, rest), kids);
    return h('button', Object.assign({ type: 'button', className: cls }, rest), kids);
  }

  function SkipLink(p) {
    return h('a', { className: 'ob-btn ob-btn-primary ob-skip', href: p.href || '#main' }, p.children || 'Skip to content');
  }

  var uid = 0;
  function TextInput(p) {
    var idRef = R.useRef(null);
    if (!idRef.current) idRef.current = p.id || 'ob-in-' + (++uid);
    var rest = Object.assign({}, p);
    ['label', 'id', 'className'].forEach(function (k) { delete rest[k]; });
    return h('div', { className: cx('ob-field', p.className) },
      p.label ? h('label', { className: 'ob-label', htmlFor: idRef.current }, p.label) : null,
      h('input', Object.assign({ id: idRef.current, className: 'ob-input', type: 'text' }, rest)));
  }

  function StatusDot(p) {
    var tone = p.tone || 'healthy';
    return h(F, null, h('span', { className: cx('ob-dot', 'ob-dot-' + tone), 'aria-hidden': 'true' }), p.label ? h('span', { className: 'ob-sr' }, p.label) : null);
  }

  function Badge(p) {
    return h('span', { className: cx('ob-badge', p.className) }, p.status ? h(StatusDot, { tone: p.status }) : null, p.children);
  }

  function SectionEyebrow(p) {
    return h(p.as || 'p', { className: cx('ob-eyebrow', p.className) }, p.children);
  }

  function Section(p) {
    return h('section', { className: cx('ob-section', p.className), id: p.id, 'aria-labelledby': p.id ? p.id + '-title' : undefined },
      p.glow ? h('div', { className: 'ob-glow ob-glow-' + p.glow, 'aria-hidden': 'true' }) : null,
      h('div', { className: 'ob-container' },
        (p.eyebrow || p.title) ? h('header', { className: 'ob-section-head' },
          p.eyebrow ? h(SectionEyebrow, null, p.eyebrow) : null,
          p.title ? h('h2', { className: 'ob-title', id: p.id ? p.id + '-title' : undefined }, p.title) : null) : null,
        p.children));
  }

  function SocialLink(s, i) {
    return h('a', { key: i, className: 'ob-btn ob-btn-ghost ob-btn-icon', href: s.href, rel: 'me' },
      s.icon || h('span', { className: 'ob-mono', 'aria-hidden': 'true', style: { fontSize: '12px' } }, s.short || s.label.slice(0, 2)),
      h('span', { className: 'ob-sr' }, s.label));
  }

  function Hero(p) {
    return h('header', { className: cx('ob-hero', p.className) },
      p.badges && p.badges.length ? h('div', { className: 'ob-row' }, p.badges.map(function (b, i) { return h(Badge, { key: i, status: b.status }, b.label); })) : null,
      h(p.headingLevel === 'xl' ? 'h1' : 'h1', { className: cx('ob-display', p.headingLevel === 'xl' ? 'ob-display-xl' : 'ob-display-xxl') }, p.headline),
      p.subtitle ? h('p', { className: 'ob-subtitle ob-hero-sub' }, p.subtitle) : null,
      h('div', { className: 'ob-row' },
        p.projectsHref ? h(Button, { variant: 'primary', href: p.projectsHref }, p.projectsLabel || 'View projects') : null,
        p.email ? h(Button, { variant: 'ghost', href: 'mailto:' + p.email, icon: 'mail' }, p.email) : null,
        p.cvHref ? h('a', { className: 'ob-textlink', href: p.cvHref, download: '' }, h(Icon, { name: 'download' }), p.cvLabel || 'Download CV (PDF)') : null,
        (p.socials || []).map(SocialLink)));
  }

  function PostHeader(p) {
    return h('header', { className: 'ob-post-header' },
      h(SectionEyebrow, null, h('a', { href: p.blogHref || '/blog' }, 'Blog'), h('span', { 'aria-hidden': 'true' }, ' / '), p.type),
      h('h1', { className: 'ob-title' }, p.title),
      p.subtitle ? h('p', { className: 'ob-subtitle' }, p.subtitle) : null);
  }

  function ProjectCard(p) {
    var stack = (p.stack || []).slice(0, 5);
    return h('article', { className: 'ob-card' },
      p.date ? h('p', { className: 'ob-caption ob-mono', style: { margin: 0, color: 'var(--mute)' } }, p.date) : null,
      h('h3', { className: 'ob-h-md' }, h('a', { className: 'ob-card-link', href: p.href }, p.title)),
      p.summary ? h('p', { className: 'ob-card-summary' }, p.summary) : null,
      stack.length ? h('ul', { className: 'ob-tags', 'aria-label': 'Stack' }, stack.map(function (s, i) { return h('li', { key: i }, h(Badge, null, s)); })) : null,
      h('span', { className: 'ob-card-read', 'aria-hidden': 'true' }, p.readLabel || 'Read'));
  }

  function TimelineItem(p) {
    var lastProject = null;
    return h('li', { className: 'ob-tl' },
      h('div', { className: 'ob-tl-head' },
        h('p', { className: 'ob-caption ob-mono ob-tl-date', style: { margin: 0 } }, p.dates),
        h('h3', { className: 'ob-h-md' }, p.role),
        p.company ? h('p', { className: 'ob-body-sm ob-tl-company' }, p.company) : null),
      h('ul', { className: 'ob-tl-list' }, (p.highlights || []).map(function (hl, i, all) {
        var proj = hl.project, next = all[i + 1];
        var showLink = proj && !(next && next.project && next.project.href === proj.href);
        return h('li', { key: i }, hl.text, showLink ? h('a', { className: 'ob-link-ul ob-tl-project', href: proj.href }, proj.label) : null);
      })));
  }
  function Timeline(p) {
    return h('div', { className: 'ob-cq' }, h('ol', { className: 'ob-timeline' }, p.items ? p.items.map(function (it, i) { return h(TimelineItem, Object.assign({ key: i }, it)); }) : p.children));
  }

  function ArticleRow(p) {
    var meta = [];
    if (p.type) meta.push(h('span', { key: 't', className: 'ob-meta-item ob-meta-type' }, p.type));
    (p.meta || []).slice(0, p.type ? 2 : 3).forEach(function (m, i) { meta.push(h('span', { key: i, className: 'ob-meta-item' }, m)); });
    var joined = [];
    meta.forEach(function (m, i) { if (i) joined.push(h('span', { key: 's' + i, className: 'ob-meta-sep', 'aria-hidden': 'true' }, ' / ')); joined.push(m); });
    return h('li', { className: 'ob-article' },
      h('div', { className: 'ob-article-main' },
        h('h3', { className: 'ob-h-sm ob-article-title' }, h('a', { href: p.href }, p.title)),
        p.summary ? h('p', { className: 'ob-article-summary', style: { marginTop: 'var(--space-sm)' } }, p.summary) : null),
      h('div', { className: 'ob-article-side' },
        h('p', { className: 'ob-meta ob-mono ob-caption' }, joined),
        p.tags && p.tags.length ? h('ul', { className: 'ob-meta-tags ob-mono ob-caption', 'aria-label': 'Tags' }, p.tags.map(function (t, i) { return h('li', { key: i }, t); })) : null),
      h('span', { className: 'ob-arrow', 'aria-hidden': 'true' }, h(Icon, { name: 'arrow-right' })));
  }
  function ArticleList(p) {
    return h('div', { className: 'ob-cq' }, h('ul', { className: 'ob-articles' }, p.items ? p.items.map(function (a, i) { return h(ArticleRow, Object.assign({ key: i }, a)); }) : p.children));
  }

  function FaqItem(p) {
    return h('details', { className: 'ob-faq', id: p.id, open: p.open || undefined },
      h('summary', null, h('h2', { className: 'ob-h-sm' }, p.question), h(Icon, { name: 'chevron-down', size: 20, className: 'ob-faq-chev' })),
      h('div', { className: 'ob-faq-answer' },
        typeof p.answer === 'string' ? h('p', null, p.answer) : p.answer,
        p.related && p.related.length ? h('div', { className: 'ob-faq-related' },
          h(SectionEyebrow, null, 'Related projects'),
          p.related.map(function (r, i) { return h('a', { key: i, className: 'ob-link-ul', href: r.href }, r.label); })) : null));
  }

  function KeyValueList(p) {
    var mode = p.mode || 'split';
    return h('dl', { className: cx('ob-kv', 'ob-kv-' + mode, p.alignKeys === 'left' && 'ob-kv-left', p.className) },
      (p.items || []).map(function (it, i) {
        var val = it.badges ? h('ul', { className: 'ob-tags' }, it.badges.map(function (b, j) { return h('li', { key: j }, h(Badge, null, b)); }))
          : it.href ? h('a', { href: it.href }, it.value) : it.value;
        return h('div', { key: i, className: 'ob-kv-row' },
          h('dt', null, it.key),
          h('dd', null, val, (it.extra || []).map(function (x, j) { return h('span', { key: j, className: 'ob-kv-extra' }, x); })));
      }));
  }

  function PageRail(p) {
    var rail = h('aside', { className: cx('ob-rail', p.sticky && 'ob-rail-sticky'), 'aria-label': p.label || 'Page facts' },
      (p.groups || []).map(function (g, i) {
        return h('div', { key: i, className: 'ob-rail-group' },
          g.heading ? h('h2', { className: 'ob-h-sm' }, g.heading) : null,
          g.items ? h(KeyValueList, { mode: 'stacked', items: g.items }) : g.content);
      }), p.railExtra);
    return h('div', { className: 'ob-cq' }, h('div', { className: 'ob-railpage' },
      p.title ? h('div', { className: 'ob-railpage-title' }, p.title) : null,
      p.railAfter ? null : h('div', { className: 'ob-railpage-rail' }, rail),
      h('div', { className: 'ob-railpage-main' }, p.children),
      p.railAfter ? h('div', { className: 'ob-railpage-rail' }, rail) : null));
  }

  function AskAi(p) {
    var st = R.useState(false), copied = st[0], setCopied = st[1];
    function copy() {
      try { navigator.clipboard.writeText(p.prompt).then(function () { setCopied(true); }); } catch (e) { /* clipboard unavailable */ }
    }
    return h('section', { className: 'ob-askai' },
      h('h2', { className: 'ob-h-sm' }, p.title || 'Ask an AI about me'),
      p.text ? h('p', { className: 'ob-body-sm' }, p.text) : null,
      h('div', { className: 'ob-askai-well' },
        h('code', null, p.prompt),
        h(Button, { variant: 'ghost', icon: 'copy', onClick: copy }, copied ? 'Copied' : 'Copy')),
      h('div', { className: 'ob-row' }, (p.targets || []).map(function (t, i) {
        return h(Button, { key: i, variant: 'outline', href: t.href, target: '_blank', rel: 'noopener', iconAfter: 'arrow-outward' }, t.label, h('span', { className: 'ob-sr' }, ' (opens in a new tab)'));
      })));
  }

  function renderCode(code) {
    if (typeof code === 'string') return code;
    var map = { fn: 't-fn', str: 't-str', val: 't-val', com: 't-com', kw: 't-kw' };
    return code.map(function (seg, i) { return typeof seg === 'string' ? seg : h('span', { key: i, className: map[seg[0]] }, seg[1]); });
  }
  function CodeWindow(p) {
    var tabs = p.tabs || null;
    var st = R.useState(0), active = st[0], setActive = st[1];
    var refs = R.useRef([]);
    var base = R.useRef('ob-cw-' + (++uid)).current;
    function onKey(e) {
      var n = tabs.length, i = active;
      if (e.key === 'ArrowRight') i = (active + 1) % n; else if (e.key === 'ArrowLeft') i = (active - 1 + n) % n; else if (e.key === 'Home') i = 0; else if (e.key === 'End') i = n - 1; else return;
      e.preventDefault(); setActive(i); refs.current[i] && refs.current[i].focus();
    }
    var head = h('div', { className: 'ob-code-head' }, h('span', { className: 'ob-pips', 'aria-hidden': 'true' }, h('i'), h('i'), h('i')),
      tabs ? h('div', { className: 'ob-tabs', role: 'tablist', 'aria-label': p.label || 'Code', onKeyDown: onKey }, tabs.map(function (t, i) {
        return h('button', { key: i, ref: function (el) { refs.current[i] = el; }, role: 'tab', id: base + '-t' + i, 'aria-controls': base + '-p', 'aria-selected': i === active ? 'true' : 'false', tabIndex: i === active ? 0 : -1, className: 'ob-tab', onClick: function () { setActive(i); } }, t.label);
      })) : h('span', { className: 'ob-code-label' }, p.label));
    var code = tabs ? tabs[active].code : p.code;
    return h('div', { className: 'ob-code' }, head,
      h('pre', tabs ? { role: 'tabpanel', id: base + '-p', 'aria-labelledby': base + '-t' + active, tabIndex: 0 } : { tabIndex: 0 }, h('code', null, renderCode(code))));
  }

  function InlineCode(p) { return h('code', { className: 'ob-icode' }, p.children); }

  function Prose(p) { return h('div', { className: cx('ob-prose', p.className) }, p.children); }

  var THEMES = [['system', 'monitor', 'System theme'], ['light', 'sun', 'Light theme'], ['dark', 'moon', 'Dark theme']];
  function ThemeSwitch(p) {
    var st = R.useState(p.value || 'system'), val = p.onChange ? p.value || 'system' : st[0];
    var name = R.useRef(p.name || 'ob-theme-' + (++uid)).current;
    function set(v) { if (p.onChange) p.onChange(v); else st[1](v); }
    return h('fieldset', { className: 'ob-theme' }, h('legend', { className: 'ob-sr' }, 'Theme'),
      THEMES.map(function (t) {
        return h('label', { key: t[0], title: t[2] },
          h('input', { type: 'radio', name: name, value: t[0], checked: val === t[0], onChange: function () { set(t[0]); } }),
          h(Icon, { name: t[1] }), h('span', { className: 'ob-sr' }, t[2]));
      }));
  }

  function NavLinks(links, cls) {
    return h('ul', { className: cls }, links.map(function (l, i) {
      return h('li', { key: i }, h('a', { className: 'ob-navlink', href: l.href, 'aria-current': l.current ? 'page' : undefined }, l.label));
    }));
  }

  function NavBar(p) {
    var links = p.links || [];
    var st = R.useState(!!p.menuOpen), open = st[0], setOpen = st[1];
    return h('div', { className: 'ob-cq' },
      h('nav', { className: 'ob-nav', 'aria-label': 'Main' },
        h('a', { className: 'ob-brand', href: p.homeHref || '/' }, h('span', { className: 'ob-logo-tile', 'aria-hidden': 'true' }, p.monogram || 'DB'), p.name),
        NavLinks(links, 'ob-navlinks'),
        h('div', { className: 'ob-nav-end' },
          h('div', { className: 'ob-nav-wide ob-row' },
            h(ThemeSwitch, { value: p.theme, onChange: p.onThemeChange }),
            p.email ? h(Button, { variant: 'outline', href: 'mailto:' + p.email }, 'Contact', h('span', { className: 'ob-sr' }, ' ' + p.email)) : null),
          h(Button, { variant: 'ghost', iconOnly: true, className: 'ob-menu-btn', icon: open ? 'close' : 'menu', 'aria-expanded': open ? 'true' : 'false', onClick: function () { setOpen(!open); } }, 'Menu'))),
      open ? h(NavMobilePanel, { links: links, email: p.email, theme: p.theme, onThemeChange: p.onThemeChange, onClose: function () { setOpen(false); } }) : null);
  }

  function NavMobilePanel(p) {
    R.useEffect(function () {
      if (!p.onClose) return;
      function k(e) { if (e.key === 'Escape') p.onClose(); }
      document.addEventListener('keydown', k);
      return function () { document.removeEventListener('keydown', k); };
    }, [p.onClose]);
    return h('div', { className: 'ob-panel', role: 'dialog', 'aria-label': 'Menu' },
      NavLinks(p.links || [], null),
      p.email ? h(Button, { variant: 'outline', href: 'mailto:' + p.email, icon: 'mail' }, p.email) : null,
      h(ThemeSwitch, { value: p.theme, onChange: p.onThemeChange }));
  }

  function Footer(p) {
    function col(title, items) {
      return h('div', null, h('h2', null, title), h('ul', null, items.map(function (it, i) {
        return h('li', { key: i }, h('a', { href: it.href, rel: it.rel }, it.icon ? h(Icon, { name: it.icon }) : null, it.label));
      })));
    }
    return h('div', { className: 'ob-cq' }, h('footer', { className: 'ob-footer' },
      h('div', { className: 'ob-container' },
        h('div', { className: 'ob-footer-cols' },
          h('div', null, h('p', { style: { margin: '0 0 var(--space-sm)', color: 'var(--ink)', fontWeight: 500 } }, p.name), p.tagline ? h('p', { style: { margin: '0 0 var(--space-lg)' } }, p.tagline) : null,
            p.email ? h('a', { href: 'mailto:' + p.email }, h(Icon, { name: 'mail' }), p.email) : null),
          p.pages ? col('Pages', p.pages) : null,
          p.profiles ? col('Elsewhere', p.profiles) : null),
        h('p', { className: 'ob-footer-copy' }, p.copyright))));
  }

  window.Obsidian = Object.assign(window.Obsidian || {}, {
    Button: Button, SkipLink: SkipLink, TextInput: TextInput, NavBar: NavBar, NavMobilePanel: NavMobilePanel, ThemeSwitch: ThemeSwitch,
    Hero: Hero, Section: Section, SectionEyebrow: SectionEyebrow, PostHeader: PostHeader, ProjectCard: ProjectCard,
    Timeline: Timeline, TimelineItem: TimelineItem, ArticleList: ArticleList, ArticleRow: ArticleRow, FaqItem: FaqItem,
    KeyValueList: KeyValueList, PageRail: PageRail, AskAi: AskAi, Badge: Badge, StatusDot: StatusDot,
    CodeWindow: CodeWindow, InlineCode: InlineCode, Prose: Prose, Footer: Footer, Icon: Icon
  });
})();
