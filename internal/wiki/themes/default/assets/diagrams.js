/* ============================================================================
   okf-wiki: diagram runtime and lightbox
   ----------------------------------------------------------------------------
   Two jobs, one script:
     1. Render `pre.mermaid` blocks with mermaid, at natural size so a wide
        topology chart is legible and pans instead of being squashed to an
        illegible sliver. The vendored bundle under BASE vendor/ is tried
        first so a container renders offline; the CDN is a fallback that only
        runs over HTTP(S) when the bundle is missing, and never from a file://
        page. A render without --vendor or OKF_WIKI_VENDOR resolves is
        therefore not offline. The runtime is fetched the first time a
        diagram nears the viewport, and each diagram renders as it arrives.
     2. Open a full-screen pan/zoom viewer when a diagram is clicked (scroll =
        zoom, drag = pan, pinch on touch, +/-/0/esc keys, focus trap).
        Dependency-free.
   If mermaid cannot be loaded the raw source stays in place: legible, not
   broken.
   ========================================================================== */
(function () {
  'use strict';

  var V = window.__WIKI_ASSET ? '?v=' + window.__WIKI_ASSET : '';
  var BASE = window.__WIKI_BASE || '/wiki/';
  // Offline bundle (mermaid + ELK, vendored into the image at build time).
  var LOCAL_BUNDLE = BASE + 'vendor/mermaid-bundle.min.mjs';
  var LOCAL_CLASSIC = BASE + 'vendor/mermaid-bundle.min.js';
  // Exact versions, not major ranges: this is a fallback for a build where the
  // vendor step was skipped, and a moving tag would mean the diagram a page
  // shows can change without the page changing. Pinned in mermaid/package.json.
  var CDN = 'https://cdn.jsdelivr.net/npm/mermaid@12.4.0/dist/mermaid.esm.min.mjs';
  var ELK_CDN = 'https://cdn.jsdelivr.net/npm/@mermaid-js/layout-elk@1.0.2/dist/mermaid-layout-elk.esm.min.mjs';

  function isDark() {
    var t = document.documentElement.getAttribute('data-theme');
    if (t === 'dark') return true;
    if (t === 'light') return false;
    return window.matchMedia('(prefers-color-scheme: dark)').matches;
  }

  // The diagram palette is read from the theme's own custom properties rather
  // than hardcoded here, so a theme recolours every diagram by declaring
  // --diagram-* in tokens.css and nothing else. A theme that wants both
  // grounds declares them per ground, the way the default does; the
  // fallbacks are the dark values, so a theme that declares none of them
  // still renders rather than an undefined one.
  function token(name, fallback) {
    var v = getComputedStyle(document.documentElement).getPropertyValue(name);
    v = (v || '').trim();
    return v || fallback;
  }

  function diagramPalette(dark) {
    var dim = function (a, b) { return dark ? b : a; };
    return {
      ground:     token('--diagram-ground', '#0C0C0D'),
      surface:    token('--diagram-surface', '#17171A'),
      surfaceAlt: token('--diagram-surface-alt', '#101012'),
      ink:        token('--diagram-ink', '#EDEDEF'),
      muted:      token('--diagram-muted', '#8A8A93'),
      line:       token('--diagram-line', '#3A3A40'),
      accent:     token('--diagram-accent', '#5FD68C'),
      accentSoft: token('--diagram-accent-soft', '#1E3A2A'),
      accentInk:  token('--diagram-accent-ink', '#6EE7A8'),
      accent2:    token('--diagram-accent-2', '#86EFAC'),
      accent3:    token('--diagram-accent-3', '#A7F3C4'),
      yellow:     token('--diagram-yellow', '#F3C83D'),
      cyan:       token('--diagram-cyan', '#67E8F9'),
      red:        token('--diagram-red', '#FCA5A5'),
      amber:      token('--diagram-amber', '#FCD34D'),
      green:      token('--diagram-green', '#86EFAC'),
      blue:       token('--diagram-blue', '#93C5FD'),
      violet:     token('--diagram-violet', '#C4B5FD'),
      pink:       token('--diagram-pink', '#F9A8D8'),
      font:       token('--diagram-font', 'Inter, ui-sans-serif, system-ui, sans-serif'),
      inverse:    dim('#0C0C0D', '#FAFAFA')
    };
  }

  // The theme's palette mapped onto mermaid's `base` theme. `base` is the only
  // mermaid theme that honours themeVariables, so every surface, border, edge,
  // label and diagram-type colour below comes from the palette above rather
  // than from mermaid's stock defaults.
  function mermaidConfig(dark, useElk) {
    var p = diagramPalette(dark);
    var cfg = {
      startOnLoad: false,
      suppressErrorRendering: true,
      securityLevel: 'strict',
      theme: 'base',

      themeVariables: {
        darkMode: dark,
        fontFamily: p.font,
        fontSize: 14,
        background: p.ground,

        primaryColor: p.surface,
        primaryTextColor: p.ink,
        primaryBorderColor: p.accent,
        secondaryColor: p.accentSoft,
        secondaryTextColor: p.ink,
        secondaryBorderColor: p.accent,
        tertiaryColor: p.surfaceAlt,
        tertiaryTextColor: p.ink,
        tertiaryBorderColor: p.line,

        mainBkg: p.surface,
        nodeBorder: p.accent,
        nodeTextColor: p.ink,

        textColor: p.ink,
        titleColor: p.ink,
        lineColor: p.accent,
        edgeLabelBackground: p.ground,
        clusterBkg: p.accentSoft,
        clusterBorder: p.line,
        labelBackground: p.ground,
        labelTextColor: p.ink,

        noteBkgColor: p.ground,
        noteTextColor: p.amber,
        noteBorderColor: p.line,
        errorBkgColor: p.surfaceAlt,
        errorTextColor: p.red,

        actorBkg: p.surface,
        actorBorder: p.accent,
        actorTextColor: p.ink,
        actorLineColor: p.line,
        signalColor: p.accent,
        signalTextColor: p.ink,
        labelBoxBkgColor: p.accentSoft,
        labelBoxBorderColor: p.accent,
        labelBoxTextColor: p.accentInk,
        loopTextColor: p.muted,
        activationBkgColor: p.accentSoft,
        activationBorderColor: p.accent,
        sequenceNumberColor: p.inverse,

        stateBkg: p.surface,
        stateBorder: p.accent,
        // Mermaid paints the state name in the node fill when this is unset,
        // so without it every state box is empty in both grounds.
        stateLabelColor: p.ink,
        compositeBackground: p.surfaceAlt,
        compositeBorder: p.line,
        labelBackgroundColor: p.ground,
        classText: p.ink,

        sectionBkgColor: p.accentSoft,
        altSectionBkgColor: p.surface,
        sectionBkgColor2: p.surfaceAlt,
        taskBkgColor: p.accent,
        taskBorderColor: p.accent,
        taskTextColor: p.inverse,
        activeTaskBkgColor: p.accent2,
        activeTaskBorderColor: p.accent2,
        doneTaskBkgColor: p.surfaceAlt,
        doneTaskBorderColor: p.line,
        critBkgColor: p.surfaceAlt,
        critBorderColor: p.red,
        todayLineColor: p.accent,
        gridColor: p.line,
        commitLabelColor: p.ink,
        commitLabelBackground: p.surfaceAlt
      },
      // Small, safe polish on mermaid's own SVG: rounded subgraph frames and a
      // consistent 1.4px stroke on nodes and edges.
      themeCSS: [
        '.cluster rect { rx: 10px; ry: 10px; }',
        '.node rect, .node circle, .node ellipse, .node polygon, .node path { stroke-width: 1.4px; }',
        '.edgePath .path { stroke-width: 1.4px; }'
      ].join('\n')
    };

    if (useElk) { cfg.layout = 'elk'; cfg.elk = { mergeEdges: true }; }

    // Each renderer reads useMaxWidth from its own config block, not from the
    // top level, so every type has to be told. Natural width is what lets a
    // wide diagram scroll sideways in its card instead of shrinking its
    // labels to fit the column.
    var TYPES = ['flowchart', 'state', 'sequence', 'class', 'er', 'gantt',
      'gitGraph', 'journey', 'mindmap', 'pie', 'quadrantChart', 'timeline',
      'xyChart', 'block', 'requirement', 'c4', 'packet', 'kanban', 'radar',
      'sankey', 'treemap', 'venn', 'architecture', 'ishikawa', 'treeView',
      'usecase', 'swimlane', 'cynefin', 'eventmodeling', 'agentflow'];
    TYPES.forEach(function (t) {
      cfg[t] = Object.assign({}, cfg[t], { useMaxWidth: false });
    });

    // The sequence diagram's font sizes are not settable from here. Its
    // renderer reads them through an accessor bound to a snapshot of its own
    // defaults, so getConfig() reports the values below while the SVG still
    // carries the default 16px inline. stylesheet.css pins those classes
    // instead; a config key here would only look like it worked.

    // Categorical scales for pie, quadrant and git diagrams. Ordered so
    // adjacent slices stay distinguishable, and every entry is a palette
    // member rather than a new value.
    var pal = [p.accent, p.yellow, p.cyan, p.violet, p.red, p.accent2,
      p.amber, p.blue, p.accent3, p.green, p.pink, p.muted];
    for (var i = 0; i < 12; i++) {
      cfg.themeVariables['pie' + (i + 1)] = pal[i];
      cfg.themeVariables['cScale' + i] = pal[i];
      if (i < 8) {
        cfg.themeVariables['git' + i] = pal[i];
        cfg.themeVariables['gitInv' + i] = p.inverse;
      }
    }
    return cfg;
  }

  // The runtime is fetched once, the first time a diagram comes near the
  // viewport, so a page whose diagrams are never scrolled to never pays for
  // it. An offline render ships only the classic bundle, which is injected
  // as a script tag, because a local module cannot be imported from file://.
  // A served page tries the ESM bundle and then the CDN.
  var mermaidRuntime = null;
  function loadMermaid() {
    if (mermaidRuntime) return mermaidRuntime;
    mermaidRuntime = (async function () {
      var localOnly = location.protocol === 'file:';
      if (!window.__WIKI_MERMAID && (localOnly || window.__WIKI_OFFLINE)) {
        try {
          await loadClassic(LOCAL_CLASSIC + V);
        } catch (e) {
          console.warn('Mermaid runtime unavailable from disk; showing diagram source:', e);
          return null;
        }
      }
      if (window.__WIKI_MERMAID) return { mermaid: window.__WIKI_MERMAID, useElk: true };
      try {
        return { mermaid: (await import(LOCAL_BUNDLE + V)).default, useElk: true };
      } catch (e) {
        if (localOnly) {
          console.warn('Mermaid runtime unavailable from disk; showing diagram source:', e);
          return null;
        }
      }
      var mermaid;
      try {
        mermaid = (await import(CDN)).default;
      } catch (err) {
        console.warn('Mermaid runtime unavailable; showing diagram source:', err);
        return null;
      }
      try {
        var elk = await import(ELK_CDN);
        mermaid.registerLayoutLoaders(elk.default);
        return { mermaid: mermaid, useElk: true };
      } catch (err) {
        console.warn('ELK layout unavailable; using default mermaid layout:', err);
        return { mermaid: mermaid, useElk: false };
      }
    })();
    return mermaidRuntime;
  }

  function loadClassic(src) {
    return new Promise(function (resolve, reject) {
      var s = document.createElement('script');
      s.src = src;
      s.onload = function () { resolve(); };
      s.onerror = function () { reject(new Error('could not load ' + src)); };
      document.head.appendChild(s);
    });
  }

  // Diagrams render one at a time, in the order they come into view, since
  // mermaid's configuration is global and a retry switches it.
  var renderQueue = Promise.resolve();
  // The palette is fixed by the first render, so every diagram on the page
  // shares one, as it did when all of them rendered at load.
  var mermaidDark = null;
  function renderOne(el) {
    if (el.__mmdQueued) return renderQueue;
    el.__mmdQueued = true;
    renderQueue = renderQueue.then(async function () {
      var rt = await loadMermaid();
      if (!rt) return;
      var mermaid = rt.mermaid;
      if (mermaidDark === null) {
        mermaidDark = isDark();
        mermaid.initialize(mermaidConfig(mermaidDark, rt.useElk));
      }
      el.__mmdSource = el.textContent;
      try {
        await mermaid.run({ nodes: [el] });
        decorate(el);
        return;
      } catch (err) {
        if (!rt.useElk) {
          console.warn('Mermaid rendering failed:', err && err.message ? err.message : err);
          showFailure(el, err);
          return;
        }
      }
      // A diagram can fail under ELK (or a theme option) yet succeed with
      // mermaid's default layout. Retry once without ELK before showing the
      // source, then put ELK back for the diagrams still to come.
      mermaid.initialize(mermaidConfig(mermaidDark, false));
      el.textContent = el.__mmdSource;
      el.removeAttribute('data-processed');
      try {
        await mermaid.run({ nodes: [el] });
        decorate(el);
      } catch (err2) {
        console.warn('Mermaid rendering failed:', err2 && err2.message ? err2.message : err2);
        showFailure(el, err2);
      }
      mermaid.initialize(mermaidConfig(mermaidDark, true));
    });
    return renderQueue;
  }

  function renderAll() {
    var nodes = Array.prototype.slice.call(document.querySelectorAll('pre.mermaid'));
    if (!nodes.length) return;
    if (!('IntersectionObserver' in window)) {
      nodes.forEach(renderOne);
      return;
    }
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (e) {
        if (!e.isIntersecting) return;
        io.unobserve(e.target);
        renderOne(e.target);
      });
    }, { rootMargin: '300px 0px' });
    nodes.forEach(function (el) { io.observe(el); });
    // A printout is best effort: diagrams not yet drawn are queued, and any
    // that finish before the print dialog snapshots the page are included.
    window.addEventListener('beforeprint', function () { nodes.forEach(renderOne); });
  }

  // A diagram that will not parse becomes a card carrying the source and the
  // parser's own message, so the mistake is readable where it is written. A
  // failed run empties the element, so the source is restored first.
  function showFailure(pre, err) {
    pre.textContent = pre.__mmdSource;
    pre.removeAttribute('data-processed');
    pre.classList.add('mermaid-fallback');

    var msg = err && err.message ? String(err.message) : 'Mermaid could not render this diagram.';
    // The parser reports the offending text after a colon; keep the whole
    // message, since the useful part varies by diagram type.
    var frame = wrapFrame(pre);
    var bar = document.createElement('div');
    bar.className = 'mermaid-toolbar';
    var kind = document.createElement('span');
    kind.className = 'mermaid-type';
    kind.textContent = 'Diagram';
    bar.appendChild(kind);
    frame.insertBefore(bar, pre);

    var card = document.createElement('div');
    card.className = 'mermaid-error';
    card.setAttribute('role', 'alert');

    var head = document.createElement('p');
    head.className = 'mermaid-error-head';
    head.textContent = 'This diagram did not render';
    var detail = document.createElement('p');
    detail.className = 'mermaid-error-detail';
    detail.textContent = msg;
    card.appendChild(head);
    card.appendChild(detail);

    // The source keeps its own element, so a reader can select and copy it.
    var src = document.createElement('pre');
    src.className = 'mermaid-error-source';
    src.textContent = pre.__mmdSource;
    card.appendChild(src);

    pre.hidden = true;
    frame.appendChild(card);
  }

  // Mermaid's own aria-roledescription, mapped to the names a reader knows.
  // An unmapped type falls through as written rather than as "diagram".
  var TYPE_NAMES = {
    'flowchart-v2': 'Flowchart',
    'sequence': 'Sequence diagram',
    'stateDiagram': 'State diagram',
    'classDiagram': 'Class diagram',
    'er': 'Entity relationship',
    'erDiagram': 'Entity relationship',
    'gantt': 'Gantt chart',
    'pie': 'Pie chart',
    'gitGraph': 'Git graph',
    'journey': 'User journey',
    'mindmap': 'Mind map',
    'mindmapDiagram': 'Mind map',
    'quadrantChart': 'Quadrant chart',
    'timeline': 'Timeline',
    'xychart': 'XY chart',
    'block': 'Block diagram',
    'requirement': 'Requirement diagram',
    'c4': 'C4 diagram'
  };

  function diagramType(pre) {
    var svg = pre.querySelector('svg');
    var role = svg ? svg.getAttribute('aria-roledescription') : '';
    if (!role) return 'Diagram';
    return TYPE_NAMES[role] || role;
  }

  // Mermaid writes the accTitle and accDescr directives as the SVG's first
  // children. Only a direct child is the drawing's own text: a <title> further
  // down belongs to one node in the drawing.
  function svgMeta(svg, tag) {
    var kids = svg.children;
    for (var i = 0; i < kids.length; i++) {
      if (kids[i].tagName && kids[i].tagName.toLowerCase() === tag) return kids[i];
    }
    return null;
  }

  // What the drawing is announced as. An author who wrote accTitle or accDescr
  // gets that text; without either the nearest preceding heading names it,
  // because a type word alone does not say which diagram on the page this is.
  function diagramName(pre, svg, type) {
    var titleEl = svgMeta(svg, 'title');
    var descrEl = svgMeta(svg, 'desc');
    var title = titleEl ? (titleEl.textContent || '').trim() : '';
    var descr = descrEl ? (descrEl.textContent || '').trim() : '';
    if (!title && !descr) {
      var heading = titleFor(pre);
      return heading ? type + ': ' + heading : '';
    }
    // The label carries what these two elements said. Chromium also reads an
    // SVG root's own <title> and <desc> as the accessible description, so
    // keeping them would have the description announced twice.
    if (titleEl) titleEl.remove();
    if (descrEl) descrEl.remove();
    // aria-description is not supported in every browser a page is read in, and
    // an attribute a browser ignores drops its text silently, so the
    // description rides in the label rather than in an attribute of its own.
    return [title, descr].filter(Boolean).join(', ');
  }

  // The drawing becomes one thing to announce. As mermaid leaves it, the inner
  // shapes are exposed on their own and a reader walks the diagram node by
  // node; as an image, its name is what is read.
  function nameDiagram(pre) {
    var svg = pre.querySelector('svg');
    if (!svg) return;
    // The type word is read through the same function the toolbar and the
    // viewer use, so a type is named in one place.
    var type = diagramType(pre);
    var name = diagramName(pre, svg, type);
    if (!name) return;
    // Mermaid points aria-labelledby and aria-describedby at its own <title>
    // and <desc> when the directives were written. Both outrank aria-label in
    // the name computation, so leaving either would drop the name built here.
    svg.removeAttribute('aria-labelledby');
    svg.removeAttribute('aria-describedby');
    svg.setAttribute('role', 'img');
    svg.setAttribute('aria-label', name);
    // Mermaid's own value is an internal type name. A reader gets the word for
    // it when the map has one, and exactly what mermaid wrote otherwise.
    if (svg.getAttribute('aria-roledescription')) {
      svg.setAttribute('aria-roledescription', type);
    }
  }

  function iconButton(cls, label, path, onClick) {
    var b = document.createElement('button');
    b.type = 'button';
    b.className = cls;
    b.setAttribute('aria-label', label);
    b.title = label;
    b.innerHTML = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" ' +
      'stroke="currentColor" stroke-width="2" aria-hidden="true">' + path + '</svg>';
    b.addEventListener('click', function (e) {
      e.stopPropagation();
      onClick();
    });
    return b;
  }

  // The card a diagram lives in. Shared by a rendered diagram and a failed
  // one, so an error gets the same frame, toolbar and width as a drawing.
  function wrapFrame(pre) {
    var existing = pre.closest('.mermaid-frame');
    if (existing) return existing;
    var frame = document.createElement('div');
    frame.className = 'mermaid-frame';
    pre.parentNode.insertBefore(frame, pre);
    frame.appendChild(pre);
    return frame;
  }

  function decorate(pre) {
    if (pre.dataset.decorated) return;
    pre.dataset.decorated = '1';
    pre.classList.add('mermaid-rendered');

    var frame = wrapFrame(pre);
    nameDiagram(pre);

    var bar = document.createElement('div');
    bar.className = 'mermaid-toolbar';
    var kind = document.createElement('span');
    kind.className = 'mermaid-type';
    kind.textContent = diagramType(pre);
    bar.appendChild(kind);

    var actions = document.createElement('span');
    actions.className = 'mermaid-actions';

    // Zoom lives in the card, not only in the viewer: these step the scale up
    // or down, and the percentage switches between the readable start and the
    // whole drawing.
    var zoom = document.createElement('span');
    zoom.className = 'mermaid-zoom';
    var out = iconButton('mermaid-zoom-out', 'Zoom out', '<path d="M5 12h14"/>',
      function () { cardZoom(frame, 0.8); });
    var pct = document.createElement('button');
    pct.type = 'button';
    pct.className = 'mermaid-zoom-pct';
    pct.setAttribute('aria-label', 'Fit the whole diagram');
    pct.title = 'Fit the whole diagram';
    pct.addEventListener('click', function (e) {
      e.stopPropagation();
      var z = frame.__zoom;
      if (z && atFit(z) && z.start !== z.fit) {
        z.scale = z.start;
        cardApply(frame);
      } else {
        cardFit(frame);
      }
    });
    var zin = iconButton('mermaid-zoom-in', 'Zoom in', '<path d="M12 5v14M5 12h14"/>',
      function () { cardZoom(frame, 1.25); });
    zoom.appendChild(out);
    zoom.appendChild(pct);
    zoom.appendChild(zin);
    actions.appendChild(zoom);

    actions.appendChild(iconButton('mermaid-copy', 'Copy diagram source',
      '<rect x="9" y="9" width="12" height="12" rx="2"/>' +
      '<path d="M5 15V5a2 2 0 0 1 2-2h10"/>',
      function () { copySource(pre, this); }));
    var expand = iconButton('mermaid-expand', 'Open diagram in full screen',
      '<path d="M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7"/>',
      function () { openLightbox(pre); });
    var expandLabel = document.createElement('span');
    expandLabel.className = 'mermaid-expand-label';
    expandLabel.textContent = 'Expand';
    expand.appendChild(expandLabel);
    actions.appendChild(expand);
    bar.appendChild(actions);
    frame.insertBefore(bar, pre);

    cardInit(frame, pct);
  }

  // The card's own zoom, separate from the viewer. The diagram is resized by
  // setting the SVG's size, so the card's scroll area takes over once the
  // drawing outgrows it.
  function naturalSize(svg) {
    var vb = svg && svg.getAttribute('viewBox');
    if (vb) {
      var p = vb.split(/[ ,]+/).map(Number);
      if (p[2] && p[3]) return { w: p[2], h: p[3] };
    }
    var r = svg ? svg.getBoundingClientRect() : null;
    return { w: (r && r.width) || 1, h: (r && r.height) || 1 };
  }

  function cardInit(frame, pct) {
    var svg = frame.querySelector('pre.mermaid svg');
    if (!svg) return;
    var nat = naturalSize(svg);
    frame.__zoom = { w: nat.w, h: nat.h, scale: 1, fit: 1, start: 1, pct: pct };
    frame.querySelector('pre.mermaid').addEventListener('scroll', function () {
      cardEdges(frame);
    }, { passive: true });
    cardStart(frame);
  }

  // A diagram opens at its fit scale or at this floor, whichever is larger, so
  // 14px diagram text never renders below about 12px. A wider drawing scrolls.
  var LEGIBLE = 0.85;

  function atFit(z) { return Math.abs(z.scale - z.fit) < 1e-6; }

  function cardStart(frame) {
    var z = frame.__zoom;
    if (!z) return;
    z.fit = cardFitScale(frame);
    z.start = Math.min(1, Math.max(z.fit, LEGIBLE));
    z.scale = z.start;
    cardApply(frame);
  }

  // The attributes the stylesheet's edge fades and the Expand label read.
  function cardEdges(frame) {
    var pre = frame.querySelector('pre.mermaid');
    if (!pre) return;
    if (pre.scrollWidth > pre.clientWidth + 1) frame.setAttribute('data-overflow', 'x');
    else frame.removeAttribute('data-overflow');
    frame.toggleAttribute('data-scrolled', pre.scrollLeft > 2);
    frame.toggleAttribute('data-at-end', pre.scrollLeft + pre.clientWidth >= pre.scrollWidth - 2);
  }

  function cardApply(frame) {
    var z = frame.__zoom;
    var svg = frame.querySelector('pre.mermaid svg');
    if (!z || !svg) return;
    svg.style.width = (z.w * z.scale) + 'px';
    svg.style.height = (z.h * z.scale) + 'px';
    svg.style.maxWidth = 'none';
    z.pct.textContent = Math.round(z.scale * 100) + '%';
    var label = atFit(z) && z.start !== z.fit ? 'Back to readable size' : 'Fit the whole diagram';
    z.pct.setAttribute('aria-label', label);
    z.pct.title = label;
    cardEdges(frame);
  }

  // The scale at which the whole drawing fits the card, never past natural size.
  function cardFitScale(frame) {
    var z = frame.__zoom;
    var pre = frame.querySelector('pre.mermaid');
    if (!z || !pre) return 1;
    var cs = getComputedStyle(pre);
    var availW = pre.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
    var cap = parseFloat(cs.maxHeight);
    var boxH = isFinite(cap) ? cap : pre.clientHeight;
    var availH = boxH - parseFloat(cs.paddingTop) - parseFloat(cs.paddingBottom);
    if (availW <= 0 || availH <= 0) return 1;
    return Math.min(availW / z.w, availH / z.h, 1);
  }

  function cardFit(frame) {
    var z = frame.__zoom;
    if (!z) return;
    z.fit = cardFitScale(frame);
    z.scale = z.fit;
    cardApply(frame);
  }

  function cardZoom(frame, f) {
    var z = frame.__zoom;
    if (!z) return;
    z.scale = clamp(z.scale * f, 0.1, 4);
    cardApply(frame);
  }

  // A width change restarts a diagram still at its start scale, and leaves a
  // zoomed one where the reader put it.
  function refitCards() {
    document.querySelectorAll('.mermaid-frame').forEach(function (frame) {
      var z = frame.__zoom;
      if (!z || Math.abs(z.scale - z.start) > 1e-6) return;
      cardStart(frame);
    });
  }
  window.addEventListener('resize', refitCards);

  // Copy the fence body, not the rendered text: the source is what a reader
  // wants to paste elsewhere. Feedback is the button's own title, so no text
  // appears in the toolbar.
  // The feedback is written onto the copy button rather than its parent, so
  // a hover or focus tooltip does not land on the zoom group beside it.
  function copySource(pre, btn) {
    var src = pre.__mmdSource || pre.textContent;
    var done = function (ok) {
      var label = ok ? 'Copied' : 'Copy failed';
      btn.setAttribute('data-copy', ok ? 'ok' : 'fail');
      btn.setAttribute('aria-label', label);
      setTimeout(function () {
        btn.removeAttribute('data-copy');
        btn.setAttribute('aria-label', 'Copy diagram source');
      }, 1200);
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(src).then(function () { done(true); }, function () { done(false); });
      return;
    }
    done(false);
  }

  /* ------------------------------------------------------------- lightbox */
  var lb = null;
  var lbGallery = null;
  var lbLoadToken = 0;
  var state = null;
  var nat = { w: 1, h: 1 };
  var prevOverflow = null;
  var prevFocus = null;
  var pointers = new Map();
  var pinch = null;

  function clamp(v, lo, hi) { return Math.min(hi, Math.max(lo, v)); }
  function zoomKeepingPoint(st, cx, cy, nextScale) {
    var k = nextScale / st.scale;
    return { scale: nextScale, tx: cx - (cx - st.tx) * k, ty: cy - (cy - st.ty) * k };
  }
  function pinchDistance(a, b) { return Math.hypot(a.x - b.x, a.y - b.y); }
  function pinchMidpoint(a, b) { return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 }; }

  var natKnown = false;

  function lbApply() {
    if (!state || !lb) return;
    lb.content.style.transform =
      'translate(' + state.tx + 'px,' + state.ty + 'px) scale(' + state.scale + ')';
    lb.pct.textContent = Math.round(state.scale * 100) + '%';
  }
  function lbZoomAt(f, cx, cy) {
    if (!state) return;
    var next = zoomKeepingPoint(state, cx, cy, clamp(state.scale * f, 0.2, 12));
    state.tx = next.tx; state.ty = next.ty; state.scale = next.scale;
    lbApply();
  }
  function lbZoom(f) {
    if (!lb) return;
    var r = lb.stage.getBoundingClientRect();
    lbZoomAt(f, r.width / 2, r.height / 2);
  }
  function lbFit() {
    if (!lb) return;
    if (!natKnown) return;
    var sw = lb.stage.clientWidth || window.innerWidth;
    var sh = lb.stage.clientHeight || (window.innerHeight - 68);
    var cw = nat.w || 1, ch = nat.h || 1;
    var fit = Math.min((sw / cw) * 0.9, (sh / ch) * 0.86);
    // Open on the whole drawing. A diagram larger than the stage is scaled
    // down to fit, because an edge off-screen is not something a reader knows
    // to pan for; a smaller one still grows a little, which is the case the
    // viewer is for. Zooming in and panning is how detail is reached.
    var scale = Math.min(fit, 1.25);
    state = { scale: scale, tx: (sw - cw * scale) / 2, ty: (sh - ch * scale) / 2, fit: scale };
    lbApply();
  }

  function buildLightbox() {
    if (lb) return lb;
    var el = document.createElement('div');
    el.className = 'wiki-lbx';
    el.setAttribute('role', 'dialog');
    el.setAttribute('aria-modal', 'true');
    el.setAttribute('aria-label', 'Image viewer');
    el.innerHTML =
      '<div class="wiki-lbx-bar">' +
        '<div class="wiki-lbx-id"><span class="wiki-lbx-pill">Diagram</span><span class="wiki-lbx-title"></span></div>' +
        '<div class="wiki-lbx-ctrls">' +
          '<button type="button" class="wiki-lbx-btn" data-act="out" aria-label="Zoom out"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M3.5 8h9"/></svg></button>' +
          '<button type="button" class="wiki-lbx-btn" data-act="fit" aria-label="Fit to screen">100%</button>' +
          '<button type="button" class="wiki-lbx-btn" data-act="in" aria-label="Zoom in"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M8 3.5v9M3.5 8h9"/></svg></button>' +
          '<button type="button" class="wiki-lbx-btn" data-act="close" aria-label="Close viewer" style="margin-left:6px"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M4 4l8 8M12 4l-8 8"/></svg></button>' +
        '</div>' +
      '</div>' +
      '<div class="wiki-lbx-stage"><div class="wiki-lbx-content"></div><div class="wiki-lbx-hint"></div></div>';
    document.body.appendChild(el);

    var rail = document.createElement('div');
    rail.className = 'wiki-lbx-rail';
    rail.setAttribute('role', 'group');
    rail.setAttribute('aria-hidden', 'true');
    rail.setAttribute('aria-label', 'Gallery');
    rail.style.display = 'none';
    el.querySelector('.wiki-lbx-stage').parentNode.appendChild(rail);

    var stage = el.querySelector('.wiki-lbx-stage');
    lb = {
      el: el, stage: stage,
      content: el.querySelector('.wiki-lbx-content'),
      title: el.querySelector('.wiki-lbx-title'),
      pill: el.querySelector('.wiki-lbx-pill'),
      pct: el.querySelector('[data-act="fit"]'),
      hint: el.querySelector('.wiki-lbx-hint'),
      rail: rail
    };

    el.querySelector('[data-act="out"]').onclick = function () { lbZoom(0.8); };
    el.querySelector('[data-act="in"]').onclick = function () { lbZoom(1.25); };
    lb.pct.onclick = function () { lbFit(); };
    el.querySelector('[data-act="close"]').onclick = function () { closeLightbox(); };
    el.addEventListener('pointerdown', function (e) { if (e.target === el) closeLightbox(); });
    // Clicking the field around the diagram closes too, which is what "click
    // outside" means once the viewer fills the screen. A drag to pan is not a
    // click, so the pointer has to stay put between down and up.
    var downAt = null;
    stage.addEventListener('pointerdown', function (e) { downAt = { x: e.clientX, y: e.clientY }; });
    stage.addEventListener('click', function (e) {
      if (e.target !== stage || !downAt) return;
      if (Math.abs(e.clientX - downAt.x) > 4 || Math.abs(e.clientY - downAt.y) > 4) return;
      closeLightbox();
    });

    stage.addEventListener('wheel', function (e) {
      e.preventDefault();
      var r = stage.getBoundingClientRect();
      lbZoomAt(Math.exp(-e.deltaY * 0.0015), e.clientX - r.left, e.clientY - r.top);
    }, { passive: false });

    stage.addEventListener('pointerdown', function (e) {
      stage.setPointerCapture(e.pointerId);
      pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
      pinch = null;
      stage.classList.add('is-grabbing');
    });
    stage.addEventListener('pointermove', function (e) {
      if (!state || !pointers.has(e.pointerId)) return;
      var prev = pointers.get(e.pointerId);
      pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
      var pts = Array.from(pointers.values());
      var r = stage.getBoundingClientRect();
      if (pts.length === 1) {
        state.tx += e.clientX - prev.x; state.ty += e.clientY - prev.y; lbApply();
      } else if (pts.length >= 2) {
        var a = pts[0], b = pts[1];
        var dist = pinchDistance(a, b);
        var m = pinchMidpoint(a, b);
        var mid = { x: m.x - r.left, y: m.y - r.top };
        if (pinch) {
          lbZoomAt(dist / pinch.dist, mid.x, mid.y);
          state.tx += mid.x - pinch.mid.x; state.ty += mid.y - pinch.mid.y; lbApply();
        }
        pinch = { dist: dist, mid: mid };
      }
    });
    var up = function (e) {
      pointers.delete(e.pointerId);
      if (pointers.size < 2) pinch = null;
      if (pointers.size === 0) stage.classList.remove('is-grabbing');
    };
    stage.addEventListener('pointerup', up);
    stage.addEventListener('pointercancel', up);
    stage.addEventListener('dblclick', function (e) {
      if (!state) return;
      var r = stage.getBoundingClientRect();
      if (state.scale > state.fit * 1.4) lbFit();
      else lbZoomAt(2 / (state.scale / state.fit), e.clientX - r.left, e.clientY - r.top);
    });

    document.addEventListener('keydown', function (e) {
      if (!lb || !lb.el.classList.contains('is-open')) return;
      if (e.key === 'Escape') closeLightbox();
      else if (e.key === 'ArrowLeft' && lbGallery) { gotoViewerIndex(lbGallery.index - 1); e.preventDefault(); }
      else if (e.key === 'ArrowRight' && lbGallery) { gotoViewerIndex(lbGallery.index + 1); e.preventDefault(); }
      else if (e.key === '+' || e.key === '=') lbZoom(1.25);
      else if (e.key === '-' || e.key === '_') lbZoom(0.8);
      else if (e.key === '0') lbFit();
      else if (e.key === 'Tab') {
        var f = Array.prototype.filter.call(lb.el.querySelectorAll('button'), function (b) { return b.offsetParent !== null; });
        if (!f.length) return;
        var first = f[0], last = f[f.length - 1], active = document.activeElement;
        var inside = lb.el.contains(active);
        if (e.shiftKey && (active === first || !inside)) { e.preventDefault(); last.focus(); }
        else if (!e.shiftKey && (active === last || !inside)) { e.preventDefault(); first.focus(); }
      }
    });
    return lb;
  }

  // A heading's own text, without the # permalink the client appends to it.
  function headingLabel(h) {
    var clone = h.cloneNode(true);
    var anchor = clone.querySelector('.heading-anchor');
    if (anchor) anchor.remove();
    return clone.textContent.trim();
  }

  function titleFor(pre) {
    // Nearest preceding heading in the article is a better label than "Diagram".
    // Start from the frame: the diagram is wrapped, so the <pre> itself has no
    // previous sibling.
    var node = pre.closest('.mermaid-frame') || pre;
    while (node && node.previousElementSibling) {
      node = node.previousElementSibling;
      if (/^H[1-4]$/.test(node.tagName)) return headingLabel(node);
    }
    var h1 = document.querySelector('article h1');
    return (h1 && headingLabel(h1)) || 'Diagram';
  }

  // showViewerImage stages one item. The pan/zoom machinery is the diagram
  // viewer's, so the reset and refit live here. A size the page already holds
  // sizes the clone right away; otherwise the clone lays out at natural size
  // and onload fixes it once the image decodes.
  function showViewerImage(item) {
    var src = item.src || (item.img && (item.img.currentSrc || item.img.getAttribute('src') || item.img.src)) || '';
    if (!src) return;
    var w = (item.img && (item.img.naturalWidth || item.img.width)) || 0;
    var h = (item.img && (item.img.naturalHeight || item.img.height)) || 0;
    var known = w > 0 && h > 0;
    natKnown = known;
    if (known) {
      nat = { w: w, h: h };
    } else {
      nat = { w: 0, h: 0 };
    }
    state = null;

    var clone = new Image();
    clone.alt = item.alt || '';
    clone.style.maxWidth = 'none';
    clone.style.display = 'block';
    if (known) {
      clone.style.width = w + 'px';
      clone.style.height = h + 'px';
    }
    var loadToken = ++lbLoadToken;
    clone.onload = function () {
      if (loadToken !== lbLoadToken || clone.parentNode !== lb.content || clone.naturalWidth === 0) return;
      nat = { w: clone.naturalWidth, h: clone.naturalHeight };
      natKnown = true;
      clone.style.width = nat.w + 'px';
      clone.style.height = nat.h + 'px';
      lbFit();
    };
    clone.onerror = function () {
      if (loadToken !== lbLoadToken || clone.parentNode !== lb.content) return;
      // The image failed to decode; the viewer stays open with the title and
      // the controls, and the readout stays honest.
      natKnown = false;
      state = null;
      if (lb.pct) lb.pct.textContent = '100%';
    };
    lb.content.style.transform = '';
    lb.content.innerHTML = '';
    lb.content.appendChild(clone);
    clone.src = src;

    if (lb.pill) lb.pill.textContent = 'Image';
    var title = item.caption || item.alt || '';
    lb.title.textContent = title.trim() ? title.trim() : 'Image';

    if (lbGallery) {
      // The rail is the hint; it says what the reader can do with the gallery.
      lb.hint.style.display = 'none';
    } else {
      lb.hint.style.display = '';
      var touch = window.matchMedia && window.matchMedia('(pointer:coarse)').matches;
      lb.hint.textContent = touch
        ? 'pinch to zoom \u00b7 drag to pan \u00b7 close to exit'
        : 'scroll to zoom \u00b7 drag to pan \u00b7 double-click to toggle \u00b7 esc to close';
    }

    if (known) {
      requestAnimationFrame(function () { requestAnimationFrame(lbFit); });
    } else {
      // Leave the clone at natural size with a scale-1 state, so zoom and
      // pan are live while it decodes; the real fit lands on onload.
      state = { scale: 1, tx: 0, ty: 0, fit: 1 };
      lbApply();
      if (lb.pct) lb.pct.textContent = '100%';
    }
  }

  // buildViewerRail creates the bottom rail once per gallery open: prev, one
  // dot per image, next and a counter. Buttons persist so keyboard focus in
  // the rail is not thrown away on navigation.
  function buildViewerRail() {
    var rail = lb.rail;
    if (!rail) return;
    rail.innerHTML = '';
    rail.style.display = 'flex';
    rail.setAttribute('aria-hidden', 'false');

    var prev = document.createElement('button');
    prev.type = 'button';
    prev.className = 'wiki-lbx-btn wiki-lbx-rail-btn';
    prev.setAttribute('aria-label', 'Previous image');
    prev.innerHTML = '&#8249;';
    prev.addEventListener('click', function () { gotoViewerIndex(lbGallery.index - 1); });

    var dots = document.createElement('div');
    dots.className = 'wiki-lbx-dots';
    dots.setAttribute('role', 'group');
    dots.setAttribute('aria-label', 'Gallery images');
    lbGallery.images.forEach(function (it, i) {
      var b = document.createElement('button');
      b.type = 'button';
      b.className = 'wiki-lbx-dot';
      b.setAttribute('aria-label', 'Go to image ' + (i + 1) + ' of ' + lbGallery.images.length);
      b.addEventListener('click', function () { gotoViewerIndex(i); });
      dots.appendChild(b);
    });

    var next = document.createElement('button');
    next.type = 'button';
    next.className = 'wiki-lbx-btn wiki-lbx-rail-btn';
    next.setAttribute('aria-label', 'Next image');
    next.innerHTML = '&#8250;';
    next.addEventListener('click', function () { gotoViewerIndex(lbGallery.index + 1); });

    var counter = document.createElement('span');
    counter.className = 'wiki-lbx-counter';
    counter.setAttribute('aria-hidden', 'true');

    rail.appendChild(prev);
    rail.appendChild(dots);
    rail.appendChild(next);
    rail.appendChild(counter);
    updateViewerRail();
  }

  // updateViewerRail refreshes the current dot and the counter in place.
  function updateViewerRail() {
    if (!lb || !lb.rail || !lbGallery) return;
    var idx = lbGallery.index;
    var dots = lb.rail.querySelectorAll('.wiki-lbx-dot');
    for (var i = 0; i < dots.length; i++) {
      if (i === idx) dots[i].setAttribute('aria-current', 'true');
      else dots[i].removeAttribute('aria-current');
    }
    var counter = lb.rail.querySelector('.wiki-lbx-counter');
    if (counter) counter.textContent = (idx + 1) + ' / ' + lbGallery.images.length;
  }

  function hideViewerRail() {
    if (!lb) return;
    if (lb.rail) {
      lb.rail.style.display = 'none';
      lb.rail.setAttribute('aria-hidden', 'true');
      lb.rail.innerHTML = '';
    }
    lb.hint.style.display = '';
    lbGallery = null;
  }

  function gotoViewerIndex(i) {
    if (!lbGallery) return;
    lbGallery.index = (i + lbGallery.images.length) % lbGallery.images.length;
    showViewerImage(lbGallery.images[lbGallery.index]);
    updateViewerRail();
  }

  // openImageLightbox stages the image on the page surface rather than on a
  // diagram ground, and, with a gallery, opens the full sequence underneath
  // the same pan/zoom machinery. A one-item gallery is the single-image case.
  function openImageLightbox(img, gallery) {
    if (!img) return;
    // gallery may be undefined (a prose image), one flat item, or the full
    // gallery context. Clamp the index once, here, before anything reads it.
    var images = gallery && gallery.images ? gallery.images : null;
    var gi = (gallery && typeof gallery.index === 'number' && isFinite(gallery.index)) ? Math.trunc(gallery.index) : 0;
    if (gi < 0 || gi >= (images ? images.length : 0)) gi = 0;
    var src = (images && images.length > 0)
      ? (images[gi].src || (img && (img.currentSrc || img.getAttribute('src') || img.src)) || '')
      : (img.currentSrc || img.getAttribute('src') || img.src);
    if (!src) return;
    if (images && images.length > 1) {
      lbGallery = { images: images, index: gi };
    } else {
      lbGallery = null;
    }
    var item;
    if (lbGallery) {
      var it = lbGallery.images[lbGallery.index];
      item = {
        img: img,
        src: it.src || src,
        alt: it.alt || (img && img.alt) || '',
        caption: it.caption || ''
      };
    } else {
      // A flat { caption, alt } or a one-image images array, or nothing at all.
      var flatCaption = (gallery && gallery.caption) || (images && images[0] && images[0].caption) || '';
      var flatAlt = (gallery && gallery.alt) || (images && images[0] && images[0].alt) || '';
      item = {
        img: img,
        src: src,
        alt: flatAlt || (img && img.alt) || '',
        caption: flatCaption
      };
    }
    buildLightbox();
    if (!lb) return;
    lb.el.setAttribute('aria-label', 'Image viewer');

    // Keep the diagram viewer's pan/zoom machinery, but present the image
    // on the page surface rather than on a diagram ground.
    lb.stage.style.background = 'var(--color-surface)';

    showViewerImage(item);
    if (lbGallery) buildViewerRail();
    else hideViewerRail();

    lb.el.classList.add('is-open');
    if (prevOverflow == null) prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    prevFocus = document.activeElement;
    var closeBtn = lb.el.querySelector('[data-act="close"]');
    if (closeBtn) { try { closeBtn.focus({ preventScroll: true }); } catch (e) {} }
  }

  // Wire the global for gallery.js, which is the only other owner of gallery
  // images. Diagram and prose images go through the click handlers below.
  window.wikiOpenImage = openImageLightbox;

  function openLightbox(pre) {
    var svg = pre && pre.querySelector('svg');
    if (!svg) return;
    lbGallery = null;
    buildLightbox();
    if (!lb) return;

    lb.stage.style.background = diagramPalette(isDark()).ground;
    lb.hint.style.display = '';
    lb.el.setAttribute('aria-label', 'Diagram viewer');

    if (lb.pill) lb.pill.textContent = 'Diagram';

    var w = 0, h = 0;
    var vb = svg.getAttribute('viewBox');
    if (vb) { var p = vb.split(/[ ,]+/).map(Number); w = p[2]; h = p[3]; }
    if (!w || !h) { var r = svg.getBoundingClientRect(); w = r.width; h = r.height; }
    nat = { w: w, h: h };
    natKnown = w > 0 && h > 0;
    state = null;

    var clone = svg.cloneNode(true);
    clone.style.width = w + 'px';
    clone.style.height = h + 'px';
    clone.style.maxWidth = 'none';
    clone.style.display = 'block';
    lb.content.style.transform = '';
    lb.content.innerHTML = '';
    lb.content.appendChild(clone);

    lb.title.textContent = titleFor(pre);
    var touch = window.matchMedia && window.matchMedia('(pointer:coarse)').matches;
    lb.hint.textContent = touch
      ? 'pinch to zoom · drag to pan · close to exit'
      : 'scroll to zoom · drag to pan · double-click to toggle · esc to close';

    lb.el.classList.add('is-open');
    if (prevOverflow == null) prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    prevFocus = document.activeElement;
    var closeBtn = lb.el.querySelector('[data-act="close"]');
    if (closeBtn) { try { closeBtn.focus({ preventScroll: true }); } catch (e) {} }
    requestAnimationFrame(function () { requestAnimationFrame(lbFit); });
  }

  function closeLightbox() {
    if (!lb) return;
    lb.el.classList.remove('is-open');
    pointers.clear();
    pinch = null;
    document.body.style.overflow = prevOverflow || '';
    prevOverflow = null;
    // Restore focus before hiding the rail: aria-hidden must not land on an
    // ancestor of the focused element.
    if (prevFocus && prevFocus.focus) { try { prevFocus.focus(); } catch (e) {} }
    hideViewerRail();
    // The viewer was closed; if focus is still inside it, take it out of the
    // now-hidden dialog.
    if (lb.el.contains(document.activeElement)) {
      try { document.activeElement.blur(); } catch (e) {}
    }
  }

  function initLightbox() {
    if (document.__wikiDiagramLb) return;
    document.__wikiDiagramLb = true;

    // Content images act as buttons into the viewer, so they need a
    // keyboard pathway alongside the click one. Diagram frames are made
    // reachable the same way through the expand button, not the svg.
   Array.from(document.querySelectorAll('.prose img')).forEach(function (img) {
      // Gallery images are owned by gallery.js; it wires the viewer and the
      // carousel, so the prose-image path must leave them alone.
      if (img.closest('.wiki-gallery')) return;
      img.setAttribute('tabindex', '0');
      img.setAttribute('role', 'button');
      img.setAttribute('aria-label', (img.alt && img.alt.trim()) ? img.alt.trim() : 'Expand image');
    });

    document.addEventListener('keydown', function (e) {
      if (e.key !== 'Enter' && e.key !== ' ') return;
      var active = document.activeElement;
      if (!(active instanceof Element) || !active.matches('.prose img') || active.closest('.wiki-gallery')) return;
      openImageLightbox(active);
      e.preventDefault();
    });

    document.addEventListener('click', function (e) {
      var target = e.target;
      if (!(target instanceof Element)) return;
      if (target.closest('.mermaid-expand')) return; // handled by the button itself
      var pre = target.closest('pre.mermaid.mermaid-rendered');
      if (pre) { openLightbox(pre); return; }
      var img = target.closest('img');
      // Only content images get the viewer; the brand mark and the wiki's own
      // chrome are meant to do their own job, and gallery images are owned by
      // gallery.js.
      if (img && img.closest('.prose') && !img.closest('.wiki-gallery')) { openImageLightbox(img); e.preventDefault(); }
    });
  }

  // Copy a code block's source to the clipboard. The button sits in the
  // block's top-right corner and carries its own feedback, so no text is added
  // to the code surface.
  function copyCode(pre, btn) {
    var code = pre.querySelector('code');
    var src = (code ? code.textContent : pre.textContent) || '';
    src = src.replace(/\n$/, '');
    var done = function (ok) {
      btn.setAttribute('data-copy', ok ? 'ok' : 'fail');
      btn.setAttribute('aria-label', ok ? 'Copied' : 'Copy failed');
      btn.title = ok ? 'Copied' : 'Copy failed';
      setTimeout(function () {
        btn.removeAttribute('data-copy');
        btn.setAttribute('aria-label', 'Copy code');
        btn.title = 'Copy code';
      }, 1200);
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(src).then(function () { done(true); }, function () { done(false); });
      return;
    }
    done(false);
  }

  // A copy affordance on every code or text block. The button is appended to
  // the block so it stays put while the code scrolls sideways.
  function enhanceCodeBlocks() {
    var blocks = document.querySelectorAll('article.prose pre');
    for (var i = 0; i < blocks.length; i++) {
      var pre = blocks[i];
      if (pre.classList.contains('mermaid')) continue;
      if (pre.dataset.codeEnhanced) continue;
      pre.dataset.codeEnhanced = '1';
      var btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'code-copy';
      btn.setAttribute('aria-label', 'Copy code');
      btn.title = 'Copy code';
      btn.innerHTML = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" ' +
        'stroke="currentColor" stroke-width="2" aria-hidden="true">' +
        '<rect x="9" y="9" width="12" height="12" rx="2"/>' +
        '<path d="M5 15V5a2 2 0 0 1 2-2h10"/></svg>';
      btn.addEventListener('click', function (e) {
        e.stopPropagation();
        var owner = e.currentTarget && e.currentTarget.parentNode;
        if (owner) copyCode(owner, e.currentTarget);
      });
      pre.appendChild(btn);
    }
  }

  function initAll() { initLightbox(); renderAll(); enhanceCodeBlocks(); }
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initAll);
  } else {
    initAll();
  }
})();
