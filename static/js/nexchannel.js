// Parallax, pinned section, horizontal scroll, dan tombol jeda. Tanpa library.
(function () {
  var root = document.documentElement;
  var reduce = window.matchMedia('(prefers-reduced-motion: reduce)');
  var nav = document.querySelector('.nav');
  var button = document.querySelector('[data-pause]');
  var layers = document.querySelectorAll('[data-speed]');
  var dive = document.querySelector('.dive');
  var voyage = document.querySelector('.voyage');
  var track = voyage && voyage.querySelector('.track');
  var panels = dive ? dive.querySelectorAll('.panel') : [];
  var paused = false, queued = false, travel = 0;
  try { paused = localStorage.getItem('nx-jeda') === '1'; } catch (e) {}

  // seberapa jauh sebuah section sudah digulir, 0 sampai 1
  function progress(el) {
    var range = el.offsetHeight - window.innerHeight;
    return range > 0 ? Math.min(1, Math.max(0, -el.getBoundingClientRect().top / range)) : 0;
  }

  // efek pin hanya dipakai bila layar cukup tinggi dan gerakan tidak dikurangi
  function setup() {
    var fx = !reduce.matches && window.innerHeight >= 560;
    root.classList.toggle('fx', fx);
    if (voyage) {
      travel = fx ? Math.max(0, track.scrollWidth - root.clientWidth) : 0;
      voyage.style.height = fx ? (window.innerHeight + travel) + 'px' : '';
      track.style.transform = '';
      if (fx) track.parentElement.scrollLeft = 0;
    }
    draw();
  }

  function draw() {
    queued = false;
    if (nav) nav.classList.toggle('is-solid', window.scrollY > 40);
    layers.forEach(function (layer) {
      var y = reduce.matches ? 0 : Math.max(0, -layer.parentElement.getBoundingClientRect().top);
      layer.style.transform = 'translate3d(0,' + Math.round(y * Number(layer.dataset.speed)) + 'px,0)';
    });
    var fx = root.classList.contains('fx');
    if (dive) {
      var p = fx ? progress(dive) : 0;
      var active = Math.min(panels.length - 1, Math.floor(p * panels.length));
      panels.forEach(function (panel, i) { panel.classList.toggle('is-on', i === active); });
      dive.querySelectorAll('.dive__view img').forEach(function (img) {
        img.style.transform = fx ? 'scale(' + (1 + p * 0.8).toFixed(3) + ')' : '';
      });
      dive.querySelector('.gauge span').style.transform = 'scaleX(' + p.toFixed(3) + ')';
    }
    if (voyage && fx) track.style.transform = 'translate3d(' + Math.round(-progress(voyage) * travel) + 'px,0,0)';
  }

  function request() {
    if (!queued) { queued = true; requestAnimationFrame(draw); }
  }

  // GIF tidak bisa dijeda lewat CSS, jadi ditukar dengan gambar diam (.png)
  function applyPause() {
    document.querySelectorAll('img[data-gif]').forEach(function (img) {
      var src = paused ? img.dataset.gif.replace(/\.gif$/, '.png') : img.dataset.gif;
      if (img.getAttribute('src') !== src) img.setAttribute('src', src);
    });
    button.textContent = paused ? 'Putar animasi' : 'Jeda animasi';
  }

  button.addEventListener('click', function () {
    paused = !paused;
    try { localStorage.setItem('nx-jeda', paused ? '1' : '0'); } catch (e) {}
    applyPause();
  });
  window.addEventListener('scroll', request, { passive: true });
  window.addEventListener('resize', setup);
  window.addEventListener('load', setup);
  reduce.addEventListener('change', setup);
  applyPause();
  setup();
})();
