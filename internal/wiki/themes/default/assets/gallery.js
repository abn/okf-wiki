/* okf-wiki: image gallery: turns the no-JS stack into a staged carousel and
   hands the stage to the full-screen viewer. The server-rendered stack is
   the content; this is the enhancement. With no script the content is still
   readable, and the image opens only where the viewer exists. */
(function () {
  'use strict';

  function openViewer(img, gallery) {
    if (typeof window.wikiOpenImage === 'function') window.wikiOpenImage(img, gallery);
  }

  // fileName reads the last path segment's stem, for captions with neither an
  // alt nor a caption.
  function fileName(src) {
    var m = (src || '').match(/\/([^\/?#]+)(?:[?#]|$)/);
    var name = m ? m[1] : src;
    var dot = name.lastIndexOf('.');
    return dot > 0 ? name.slice(0, dot) : name;
  }

  function enhance(wrapper) {
    var figs = wrapper.querySelectorAll(':scope > .wiki-gallery-figure');
    if (!figs.length) return;
    var items = [];
    for (var i = 0; i < figs.length; i++) {
      var img = figs[i].querySelector('img');
      if (!img) continue;
      var cap = figs[i].querySelector('.wiki-gallery-caption');
      var alt = img.getAttribute('alt') || '';
      var rawCaption = cap ? cap.textContent.trim() : '';
      var src = img.getAttribute('src') || '';
      items.push({
        img: img,
        src: src,
        alt: alt,
        // The caption carries the display title everywhere: the carousel
        // caption and the viewer's title. Alt is the fallback, then the
        // file name, so the viewer never opens on a blank title.
        caption: rawCaption || alt || fileName(src) || 'Image'
      });
    }
    if (!items.length) return;

    if (items.length === 1) {
      // A single image is a prose image, not a carousel: keep the stack and
      // wire the viewer the same way the prose images are wired.
      var single = items[0];
      single.img.setAttribute('role', 'button');
      single.img.setAttribute('tabindex', '0');
      single.img.setAttribute('aria-label', single.alt && single.alt.trim() ? single.alt.trim() : 'Expand image');
      function openSingle() {
        openViewer(single.img, { caption: single.caption, alt: single.alt });
      }
      single.img.addEventListener('click', function (e) {
        e.preventDefault();
        openSingle();
      });
      single.img.addEventListener('keydown', function (e) {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          openSingle();
        }
      });
      return;
    }

    wrapper.classList.add('is-enhanced');
    wrapper.setAttribute('role', 'group');
    wrapper.setAttribute('aria-roledescription', 'carousel');
    wrapper.setAttribute('aria-label', 'Image gallery');
    wrapper.innerHTML = '';

    var stage = document.createElement('div');
    stage.className = 'wiki-gallery-stage';
    stage.setAttribute('tabindex', '0');
    stage.setAttribute('role', 'button');
    stage.setAttribute('aria-label', 'Open the gallery in the full-screen view');
    var stageImg = document.createElement('img');
    stageImg.setAttribute('loading', 'lazy');
    stage.appendChild(stageImg);

    var captionEl = document.createElement('div');
    captionEl.className = 'wiki-gallery-caption';
    captionEl.setAttribute('aria-live', 'polite');

    var controls = document.createElement('div');
    controls.className = 'wiki-gallery-controls';
    controls.setAttribute('role', 'group');
    controls.setAttribute('aria-label', 'Gallery controls');

    var prevBtn = document.createElement('button');
    prevBtn.type = 'button';
    prevBtn.className = 'wiki-gallery-prev';
    prevBtn.setAttribute('aria-label', 'Previous image');
    prevBtn.innerHTML = '&#8249;';

    var dots = document.createElement('div');
    dots.className = 'wiki-gallery-dots';
    dots.setAttribute('role', 'group');
    dots.setAttribute('aria-label', 'Gallery images');

    var nextBtn = document.createElement('button');
    nextBtn.type = 'button';
    nextBtn.className = 'wiki-gallery-next';
    nextBtn.setAttribute('aria-label', 'Next image');
    nextBtn.innerHTML = '&#8250;';

    var counter = document.createElement('span');
    counter.className = 'wiki-gallery-counter';
    counter.setAttribute('aria-hidden', 'true');

    var index = 0;
    var dotBtns = [];

    function show(i) {
      index = (i + items.length) % items.length;
      var it = items[index];
      stageImg.src = it.src;
      stageImg.alt = it.alt;
      captionEl.textContent = it.caption;
      counter.textContent = (index + 1) + ' / ' + items.length;
      for (var d = 0; d < dotBtns.length; d++) {
        if (d === index) dotBtns[d].setAttribute('aria-current', 'true');
        else dotBtns[d].removeAttribute('aria-current');
      }
    }

    for (var j = 0; j < items.length; j++) {
      (function (j) {
        var b = document.createElement('button');
        b.type = 'button';
        b.className = 'wiki-gallery-dot';
        b.setAttribute('aria-label', 'Go to image ' + (j + 1) + ' of ' + items.length);
        b.addEventListener('click', function () { show(j); });
        dots.appendChild(b);
        dotBtns.push(b);
      })(j);
    }

    prevBtn.addEventListener('click', function () { show(index - 1); });
    nextBtn.addEventListener('click', function () { show(index + 1); });

    function open() {
      openViewer(stageImg, { images: items, index: index });
    }
    stage.addEventListener('click', open);
    stage.addEventListener('keydown', function (e) {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        open();
      }
    });

    wrapper.addEventListener('keydown', function (e) {
      if (e.key === 'ArrowLeft') { e.preventDefault(); show(index - 1); }
      else if (e.key === 'ArrowRight') { e.preventDefault(); show(index + 1); }
      else if (e.key === 'Home') { e.preventDefault(); show(0); }
      else if (e.key === 'End') { e.preventDefault(); show(items.length - 1); }
    });

    controls.appendChild(prevBtn);
    controls.appendChild(dots);
    controls.appendChild(nextBtn);
    controls.appendChild(counter);

    wrapper.appendChild(stage);
    wrapper.appendChild(captionEl);
    wrapper.appendChild(controls);

    show(0);
  }

  function init() {
    var wrappers = document.querySelectorAll('.wiki-gallery');
    for (var i = 0; i < wrappers.length; i++) enhance(wrappers[i]);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
