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
