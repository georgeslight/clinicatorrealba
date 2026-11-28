// Renders the two clinic locations on one map. The sede list arrives as JSON on
// the container so the coordinates live in Go, not in this file.
(function () {
  var el = document.getElementById('sedes-map');
  if (!el || !window.L) return;

  var sedes;
  try {
    sedes = JSON.parse(el.dataset.sedes || '[]');
  } catch (e) {
    return;
  }
  if (!sedes.length) return;

  // Leaflet prepends imagePath to these names, so keep them relative and set the
  // path explicitly instead of relying on its CSS-based detection.
  L.Icon.Default.imagePath = '/public/js/leaflet/images/';
  L.Icon.Default.mergeOptions({
    iconUrl: 'marker-icon.png',
    iconRetinaUrl: 'marker-icon-2x.png',
    shadowUrl: 'marker-shadow.png',
  });

  var map = L.map(el, { scrollWheelZoom: false });
  L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
  }).addTo(map);

  // The page scrolls with the wheel; the map only takes it once the user clicks in.
  map.on('focus click', function () { map.scrollWheelZoom.enable(); });
  map.on('blur mouseout', function () { map.scrollWheelZoom.disable(); });

  var escapeHtml = function (value) {
    return String(value).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  };

  var points = sedes.map(function (sede) {
    var marker = L.marker([sede.lat, sede.lng]).addTo(map);
    marker.bindPopup(
      '<strong>' + escapeHtml(sede.name) + '</strong><br>' + escapeHtml(sede.address) +
      '<br><a href="' + escapeHtml(sede.directions) + '" target="_blank" rel="noopener noreferrer">Cómo llegar →</a>'
    );
    return [sede.lat, sede.lng];
  });

  map.fitBounds(points, { padding: [56, 56] });
})();
