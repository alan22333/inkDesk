// Clicking the toolbar button converts the active page to HTML and posts it
// to InkDesk's localhost clip endpoint. InkDesk answers with JSON and the
// badge shows ✓ on success or ! on failure.
chrome.action.onClicked.addListener(async (tab) => {
  if (!tab || tab.id === undefined) return;
  const setBadge = async (text, color) => {
    try {
      await chrome.action.setBadgeText({ tabId: tab.id, text });
      await chrome.action.setBadgeBackgroundColor({ tabId: tab.id, color });
    } catch {
      // tab may have closed
    }
  };
  try {
    const [result] = await chrome.scripting.executeScript({
      target: { tabId: tab.id },
      func: () => ({
        title: document.title,
        url: location.href,
        html: document.documentElement.outerHTML,
      }),
    });
    const page = result?.result;
    if (!page || !page.html) throw new Error("empty page");
    const resp = await fetch("http://127.0.0.1:4777/clip", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-InkDesk-Clip": "1" },
      body: JSON.stringify(page),
    });
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    await setBadge("✓", "#2f7d4f");
  } catch {
    await setBadge("!", "#b3362b");
  }
});
