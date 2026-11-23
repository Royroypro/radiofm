/* Botón «Instalar app» (PWA): instala la web como una aplicación, sin Google Play.
   - Chrome/Edge: abre el diálogo de instalación del navegador.
   - iPhone y navegadores sin ese diálogo: muestra los pasos para hacerlo a mano.
   - Ya abierta como app: oculta el botón.
   En teléfonos muestra además una franja bajo la cabecera, que se puede cerrar (7 días). */
(function () {
  'use strict';
  var buttons = Array.prototype.slice.call(document.querySelectorAll('[data-pwa-install]'));
  var installPrompt = null;
  var strip = document.querySelector('[data-pwa-strip]');
  var STRIP_KEY = 'rc_pwa_strip_closed', STRIP_DAYS = 7;

  // localStorage puede fallar (modo privado): entonces la franja vuelve a aparecer.
  function stripClosed() {
    try {
      return Date.now() - Number(window.localStorage.getItem(STRIP_KEY) || 0) < STRIP_DAYS * 864e5;
    } catch (e) { return false; }
  }
  function closeStrip() {
    if (strip) strip.hidden = true;
    try { window.localStorage.setItem(STRIP_KEY, String(Date.now())); } catch (e) { /* sin almacenamiento */ }
  }

  if ('serviceWorker' in navigator) {
    window.addEventListener('load', function () {
      navigator.serviceWorker.register('/sw.js').catch(function () { /* la web sigue funcionando */ });
    });
  }

  function standalone() {
    return window.navigator.standalone === true ||
      (window.matchMedia && window.matchMedia('(display-mode: standalone)').matches);
  }
  function hide() {
    buttons.forEach(function (b) { b.hidden = true; });
    if (strip) strip.hidden = true;
  }
  if (standalone()) { hide(); return; }
  if (strip) {
    strip.hidden = stripClosed();
    strip.querySelector('[data-pwa-strip-close]').addEventListener('click', closeStrip);
  }

  window.addEventListener('beforeinstallprompt', function (e) {
    e.preventDefault();
    installPrompt = e;
  });
  window.addEventListener('appinstalled', function () { installPrompt = null; hide(); });

  // Los pasos dependen del dispositivo y del navegador.
  function steps() {
    var ua = navigator.userAgent;
    var ios = /iPhone|iPad|iPod/.test(ua) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
    if (/FBAN|FBAV|Instagram|WhatsApp|TikTok|Line\//.test(ua)) {
      return ['Estás dentro de otra aplicación.', 'Abre esta página en ' + (ios ? 'Safari' : 'Chrome') +
        ' (menú ⋮ o ··· → «Abrir en el navegador»).', 'Vuelve a tocar «Instalar app».'];
    }
    if (ios) {
      return ['Abre esta página en Safari.', 'Toca el botón Compartir (cuadrado con flecha).',
        'Elige «Agregar a inicio» y confirma.'];
    }
    if (/Android/.test(ua)) {
      return ['Abre el menú ⋮ del navegador.', 'Toca «Instalar aplicación» o «Agregar a la pantalla principal».',
        'Confirma con «Instalar».'];
    }
    return ['Usa Chrome o Edge.', 'Toca el ícono de instalar al final de la barra de direcciones (o menú ⋮ → «Instalar»).',
      'Confirma con «Instalar».'];
  }

  function help() {
    var d = document.getElementById('pwa-help');
    if (!d) {
      d = document.createElement('dialog');
      d.id = 'pwa-help';
      d.className = 'pwa-help';
      var h = document.createElement('h2');
      h.textContent = 'Instalar la app';
      var ol = document.createElement('ol');
      steps().forEach(function (s) {
        var li = document.createElement('li');
        li.textContent = s;
        ol.appendChild(li);
      });
      var note = document.createElement('p');
      note.textContent = 'Si ya la instalaste, búscala entre tus aplicaciones.';
      var close = document.createElement('button');
      close.type = 'button';
      close.textContent = 'Entendido';
      close.addEventListener('click', function () { d.close(); });
      d.appendChild(h); d.appendChild(ol); d.appendChild(note); d.appendChild(close);
      document.body.appendChild(d);
    }
    if (d.showModal) d.showModal(); else d.setAttribute('open', '');
  }

  buttons.forEach(function (b) {
    b.addEventListener('click', function () {
      if (!installPrompt) { help(); return; }
      var p = installPrompt;
      installPrompt = null; // el navegador solo permite usarlo una vez
      p.prompt();
      p.userChoice.then(function (c) { if (c.outcome === 'accepted') hide(); }).catch(function () {});
    });
  });
})();
