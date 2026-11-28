// Loaded synchronously in <head>: the theme class must be set before first
// paint or the page flashes light. It lives in a file, not an inline <script>,
// so the CSP can stay free of 'unsafe-inline' for scripts.
(function () {
	try {
		var t = localStorage.getItem("theme");
		if (t === "dark" || (!t && window.matchMedia("(prefers-color-scheme: dark)").matches)) {
			document.documentElement.classList.add("dark");
		}
	} catch (e) {}
})();

// Runs fn once, when el is within rootMargin of the viewport. Sliders and the
// reviews widget use it so their cloning/fetching does not run during load.
window.onNearViewport = function (el, fn, rootMargin) {
	if (!('IntersectionObserver' in window)) return fn();
	var io = new IntersectionObserver(function (entries) {
		if (!entries.some(function (e) { return e.isIntersecting; })) return;
		io.disconnect();
		fn();
	}, { rootMargin: rootMargin || '400px' });
	io.observe(el);
};

// Reveal every [data-reveal] section as it scrolls in. Without this class
// the sections are plain visible boxes, so no-JS and reduced-motion users
// never see hidden content.
if ('IntersectionObserver' in window && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
	document.documentElement.classList.add('reveal-ready');
	document.addEventListener('DOMContentLoaded', function () {
		Array.prototype.forEach.call(document.querySelectorAll('[data-reveal]'), function (el) {
			window.onNearViewport(el, function () { el.classList.add('is-in'); }, '0px 0px -60px 0px');
		});
	});
}

// Muted autoplay is still refused on low power mode, data saver and in-app
// webviews, where only a gesture grants playback: retry on the first one and
// stop once the clip has played, so its pause button is never overridden.
(function () {
	var started = new WeakSet();
	var pending = [];
	var events = ['pointerdown', 'pointerup', 'keydown'];

	function resume() {
		pending = pending.filter(function (video) {
			if (started.has(video) || !video.paused) return false;
			var attempt = video.play();
			if (attempt) attempt.catch(function () {});
			return true;
		});
		if (pending.length) return;
		events.forEach(function (type) { window.removeEventListener(type, resume); });
		document.removeEventListener('visibilitychange', onVisible);
	}

	function onVisible() {
		if (!document.hidden) resume();
	}

	document.addEventListener('DOMContentLoaded', function () {
		pending = Array.prototype.slice.call(document.querySelectorAll('video[autoplay]'));
		if (!pending.length) return;
		pending.forEach(function (video) {
			video.addEventListener('play', function () { started.add(video); }, { once: true });
		});
		events.forEach(function (type) { window.addEventListener(type, resume, { passive: true }); });
		document.addEventListener('visibilitychange', onVisible);
		resume();
	});
})();

// Theme toggle. Delegated from the document so the button needs no inline
// handler, which a strict CSP would block.
document.addEventListener('click', function (event) {
	var button = event.target.closest('[data-theme-toggle]');
	if (!button) return;
	var dark = document.documentElement.classList.toggle('dark');
	try {
		localStorage.setItem('theme', dark ? 'dark' : 'light');
	} catch (e) {}
});
