/* Service worker de la app instalable (PWA) de la radio.
   Se sirve en /sw.js para controlar todo el sitio.

   A propósito NO guarda nada en caché: la radio, la TV, /api y los paneles van
   siempre directo a la red, sin pasar por aquí. Solo atiende las páginas públicas
   para mostrar un aviso claro si no hay internet. */
'use strict';

var PAGES = ['/', '/programacion', '/contacto', '/privacidad'];
var OFFLINE = '<!doctype html><html lang="es"><head><meta charset="utf-8">' +
  '<meta name="viewport" content="width=device-width,initial-scale=1"><title>Sin conexión</title>' +
  '<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#0a1a6b;color:#fff;' +
  'font-family:system-ui,sans-serif;text-align:center;padding:24px}button{margin-top:12px;padding:12px 24px;' +
  'border:0;border-radius:999px;background:#ff1e1e;color:#fff;font-weight:700;font-size:1rem}</style></head>' +
  '<body><div><h1>Sin conexión</h1><p>Revisa tu internet para escuchar la radio.</p>' +
  '<button onclick="location.reload()">Reintentar</button></div></body></html>';

self.addEventListener('install', function () { self.skipWaiting(); });
self.addEventListener('activate', function (e) { e.waitUntil(self.clients.claim()); });

self.addEventListener('fetch', function (e) {
  var req = e.request;
  if (req.method !== 'GET' || req.mode !== 'navigate') return;
  var url = new URL(req.url);
  if (url.origin !== self.location.origin || PAGES.indexOf(url.pathname) < 0) return;
  e.respondWith(fetch(req).catch(function () {
    return new Response(OFFLINE, { status: 503, headers: { 'Content-Type': 'text/html; charset=utf-8' } });
  }));
});
