(function () {
  var root = document.documentElement;
  root.classList.add('js');
  var chapters = [].slice.call(document.querySelectorAll('section.chapter'));
  var side = document.getElementById('side');
  var menu = document.getElementById('menu');

  function closeNav() {
    root.classList.remove('nav-open');
    menu.setAttribute('aria-expanded', 'false');
  }

  // #ch02 で章を、#ch02-zero で章内の節を表示する
  function route() {
    var hash = '';
    try { hash = decodeURIComponent(location.hash.slice(1)); } catch (e) { hash = ''; }
    var m = /^(home|ch\d\d)/.exec(hash);
    var id = m && document.getElementById(m[1]) ? m[1] : 'home';
    chapters.forEach(function (c) { c.classList.toggle('on', c.id === id); });
    [].forEach.call(side.querySelectorAll('li[data-ch]'), function (li) {
      li.classList.toggle('on', li.getAttribute('data-ch') === id);
    });
    [].forEach.call(side.querySelectorAll('.sub a'), function (a) {
      a.classList.toggle('cur', a.getAttribute('href') === '#' + hash);
    });
    closeNav();
    var target = hash && hash !== id ? document.getElementById(hash) : null;
    if (target) { target.scrollIntoView(); } else { window.scrollTo(0, 0); }
  }
  window.addEventListener('hashchange', route);
  route();

  menu.addEventListener('click', function () {
    var open = root.classList.toggle('nav-open');
    menu.setAttribute('aria-expanded', open ? 'true' : 'false');
  });
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape') closeNav(); });
  document.addEventListener('click', function (e) {
    if (root.classList.contains('nav-open') && !side.contains(e.target) && e.target !== menu) closeNav();
  });

  // コードのコピー
  document.addEventListener('click', function (e) {
    var btn = e.target.closest ? e.target.closest('.copy') : null;
    if (!btn) return;
    var pre = btn.closest('.code').querySelector('pre');
    var done = function (label) {
      btn.textContent = label;
      setTimeout(function () { btn.textContent = 'コピー'; }, 1400);
    };
    try {
      navigator.clipboard.writeText(pre.textContent).then(function () { done('コピーしました'); }, function () { done('コピーできません'); });
    } catch (err) { done('コピーできません'); }
  });

  // 印刷するときは解答をすべて開く
  window.addEventListener('beforeprint', function () {
    [].forEach.call(document.querySelectorAll('details'), function (d) { d.open = true; });
  });
})();
