export const HTML_PREVIEW_SANDBOX = "allow-scripts allow-forms allow-modals allow-popups allow-popups-to-escape-sandbox"

export const HTML_LINK_SCRIPT = `<script>
addEventListener("click", function (event) {
  if (event.defaultPrevented) return;
  var link = event.target instanceof Element ? event.target.closest("a[href]") : null;
  if (!link) return;
  var href = (link.getAttribute("href") || "").trim();
  if (href.charAt(0) === "#") {
    event.preventDefault();
    var id = href.slice(1);
    try { id = decodeURIComponent(id); } catch (error) {}
    var target = id ? document.getElementById(id) || document.getElementsByName(id)[0] : document.documentElement;
    if (target) target.scrollIntoView();
  } else if (/^https?:\\/\\//i.test(href)) {
    event.preventDefault();
    window.open(href, "_blank", "noopener");
  } else if (!/^[a-z][a-z0-9+.-]*:/i.test(href)) {
    event.preventDefault();
  }
});
</script>`

export function htmlPreviewDocument(html: string) {
  return html + HTML_LINK_SCRIPT
}
