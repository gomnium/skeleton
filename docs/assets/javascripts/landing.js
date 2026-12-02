async function readBuild(feed, project) {
  const url = new URL(feed, location.href);
  if (url.origin !== location.origin) throw new Error("Unexpected feed origin");
  const response = await fetch(url, {
    credentials: "same-origin", cache: "no-store", signal: AbortSignal.timeout(10000)
  });
  if (!response.ok) throw new Error("Feed unavailable");
  const data = await response.json();
  if (data.project !== project || !/^[0-9a-f]{40}$/.test(data.commit)
      || (data.tag != null && typeof data.tag !== "string")
      || !Number.isSafeInteger(data.pipeline) || data.pipeline < 1) throw new Error("Invalid build");
  return data;
}

async function refreshDeskLabel(label) {
  if (label.dataset.checking) return;
  label.dataset.checking = "true";
  const { feed, repository, product } = label.dataset;
  try {
    const data = await readBuild(feed, product);
    const version = label.querySelector(".desk-version");
    const build = label.querySelector(".desk-build");
    version.textContent = data.tag || data.commit.slice(0, 8);
    version.href = repository + "/-/commit/" + data.commit;
    build.textContent = "#" + data.pipeline;
    build.href = repository + "/-/pipelines/" + data.pipeline;
    label.title = "Latest published default-branch build";
  } catch {
    label.title = "Open GitLab for current build details";
  } finally {
    delete label.dataset.checking;
  }
}

function refreshDesk() {
  if (!document.hidden) document.querySelectorAll("[data-product][data-feed]").forEach(refreshDeskLabel);
}
window.addEventListener("pageshow", refreshDesk);
document.addEventListener("visibilitychange", refreshDesk);
if (typeof document$ !== "undefined") document$.subscribe(refreshDesk);
if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", refreshDesk);
else refreshDesk();
window.setInterval(refreshDesk, 60000);
