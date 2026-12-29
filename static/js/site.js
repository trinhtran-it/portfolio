// Opens a video in a popup. Without this script the link opens the video file itself.
document.querySelectorAll("a[data-dialog]").forEach((link) => {
  const dialog = document.getElementById(link.dataset.dialog);
  if (!dialog || typeof dialog.showModal !== "function") return;
  const video = dialog.querySelector("video");

  link.addEventListener("click", (event) => {
    event.preventDefault();
    dialog.showModal();
    if (video) video.play().catch(() => {});
  });
  // Stop the sound whenever the popup closes: close button, Esc or a click outside.
  dialog.addEventListener("close", () => { if (video) video.pause(); });
  dialog.addEventListener("click", (event) => { if (event.target === dialog) dialog.close(); });
  dialog.querySelectorAll("[data-close]").forEach((b) => b.addEventListener("click", () => dialog.close()));
});

// Picture galleries: swipe or scroll works without this; the script adds arrows and a counter.
document.querySelectorAll("[data-gallery]").forEach((gallery) => {
  const track = gallery.querySelector(".gallery-track");
  const count = gallery.querySelector("[data-count]");
  const total = track.children.length;
  if (total < 2) return;
  const index = () => Math.round(track.scrollLeft / track.clientWidth);
  const go = (i) => track.scrollTo({ left: ((i + total) % total) * track.clientWidth });

  gallery.querySelectorAll("[hidden]").forEach((el) => el.removeAttribute("hidden"));
  gallery.querySelector("[data-prev]").addEventListener("click", () => go(index() - 1));
  gallery.querySelector("[data-next]").addEventListener("click", () => go(index() + 1));
  track.addEventListener("keydown", (event) => {
    if (event.key === "ArrowLeft") { event.preventDefault(); go(index() - 1); }
    if (event.key === "ArrowRight") { event.preventDefault(); go(index() + 1); }
  });
  track.addEventListener("scroll", () => { count.textContent = `${index() + 1} / ${total}`; }, { passive: true });
});
