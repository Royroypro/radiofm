/* Botón «Instalar app» (PWA): instala la web como una aplicación, sin Google Play.
   - Chrome/Edge: abre el diálogo de instalación del navegador.
   - iPhone y navegadores sin ese diálogo: muestra los pasos para hacerlo a mano.
   - Ya abierta como app: oculta el botón. */
(function () {
  'use strict';
  var buttons = Array.prototype.slice.call(document.querySelectorAll('[data-pwa-install]'));
  var installPrompt = null;

  if ('serviceWorker' in navigator) {
    window.addEventListener('load', function () {
      navigator.serviceWorker.register('/sw.js').catch(function () { /* la web sigue funcionando */ });
    });
  }

  function standalone() {
    return window.navigator.standalone === true ||
      (window.matchMedia && window.matchMedia('(display-mode: standalone)').matches);
  }
  function hide() { buttons.forEach(function (b) { b.hidden = true; }); }
  if (standalone()) { hide(); return; }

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
