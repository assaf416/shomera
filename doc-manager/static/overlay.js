// Shared overlay renderer for medical forms.
// Positions answer values on a background form image using PERCENTAGE
// coordinates from the template field-map, so it is resolution-independent.
//
// Two modes:
//   * Precise mode  (template.coordW set): top-left anchoring + font sizes
//     scaled to the form's actual rendered width. Used for real insurer
//     scans where coordinates were authored in a fixed px space.
//   * Legacy mode   (no coordW): center-anchoring + vw font sizing.
//
// renderOverlay(hostEl, template, answers, signatureDataUrl)

(function (global) {
  function el(tag, style) {
    var e = document.createElement(tag);
    if (style) e.setAttribute('style', style);
    return e;
  }

  function renderOverlay(host, tmpl, answers, signature) {
    answers = answers || {};
    host.innerHTML = '';
    host.style.position = 'relative';
    host.style.width = '100%';
    host.style.maxWidth = (tmpl.w || 794) + 'px';
    host.style.margin = '0 auto';
    host.style.background = '#fff';
    host.style.boxShadow = '0 2px 14px rgba(16,42,99,.12)';

    // Background: one image (tmpl.bg) or several stacked pages (tmpl.pages).
    var pageImgs = [];
    var srcs = (tmpl.pages && tmpl.pages.length) ? tmpl.pages : [tmpl.bg];
    srcs.forEach(function (src) {
      var im = el('img', 'display:block;width:100%;height:auto;');
      im.src = src;
      host.appendChild(im);
      pageImgs.push(im);
    });

    var layer = el('div', 'position:absolute;inset:0;');
    host.appendChild(layer);

    var precise = !!tmpl.coordW;
    var textEls = []; // {el, px} — rescaled to form width in precise mode
    var sigEls = [];  // {el, px} — signature heights

    function anchorTransform(align) {
      if (align === 'right') return 'translateX(-100%)';
      if (align === 'center') return 'translateX(-50%)';
      return '';
    }

    function addText(x, y, align, content, opt) {
      opt = opt || {};
      var d = document.createElement('div');
      var s = 'position:absolute;left:' + x + '%;top:' + y + '%;color:' + (opt.color || '#12213b') +
              ';font-weight:' + (opt.bold ? '800' : '600') + ';text-align:' + (align || 'left') + ';';
      if (precise) {
        if (opt.width) { s += 'width:' + opt.width + '%;white-space:pre-wrap;line-height:1.25;'; }
        else { s += 'white-space:nowrap;'; }
        var tr = anchorTransform(align);
        if (tr) s += 'transform:' + tr + ';';
      } else {
        s += 'white-space:nowrap;transform:translate(' +
             (align === 'center' ? '-50%' : (align === 'right' ? '-100%' : '0')) + ',-50%);' +
             'font-size:calc(' + (opt.size || 1.2) + ' * 0.9vw);';
      }
      d.setAttribute('style', s);
      d.textContent = content;
      layer.appendChild(d);
      if (precise) textEls.push({ el: d, px: opt.fontPx || 14 });
      return d;
    }

    (tmpl.fields || []).forEach(function (f) {
      if (f.hidden) return;
      var v = answers[f.key];
      if (f.type === 'text' || f.type === 'textarea') {
        if (!v) return;
        addText(f.x, f.y, f.align || (precise ? 'left' : 'center'), v,
          { fontPx: f.fontPx, size: f.size, color: f.color, bold: f.bold, width: f.type === 'textarea' ? (f.w || 50) : 0 });
      } else if (f.type === 'yesno') {
        if (v !== 'yes' && v !== 'no') return;
        var x = v === 'yes' ? f.xYes : f.xNo;
        var mark = v === 'yes' ? (f.yesMark || '✓') : (f.noMark || '✓');
        addText(x, f.y, f.align || (precise ? 'left' : 'center'), mark,
          { fontPx: f.fontPx, size: f.size || 1.5, bold: true });
      } else if (f.type === 'signature') {
        // per-field signature/stamp data-url in answers wins; otherwise the shared signature param
        var sig = (v && String(v).indexOf('data:') === 0) ? v : signature;
        if (!sig) return;
        if (precise) {
          var si = el('img', 'position:absolute;left:' + f.x + '%;top:' + f.y + '%;width:auto;');
          si.src = sig;
          layer.appendChild(si);
          sigEls.push({ el: si, px: f.hpx || 70 });
        } else {
          var box = el('div', 'position:absolute;left:' + f.x + '%;top:' + f.y + '%;width:' + f.w +
            '%;height:' + (f.h || 6) + '%;display:flex;align-items:center;justify-content:center;');
          var im = el('img', 'max-width:100%;max-height:100%;');
          im.src = sig;
          box.appendChild(im);
          layer.appendChild(box);
        }
      }
    });

    if (precise) {
      var rescale = function () {
        var s = host.clientWidth / tmpl.coordW;
        textEls.forEach(function (t) { t.el.style.fontSize = (t.px * s) + 'px'; });
        sigEls.forEach(function (t) { t.el.style.height = (t.px * s) + 'px'; });
      };
      pageImgs.forEach(function (im) { im.addEventListener('load', rescale); });
      rescale();
      global.addEventListener('resize', rescale);
    }
  }

  global.renderOverlay = renderOverlay;
})(window);
