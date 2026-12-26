package report

const paginateInBrowserScript = `<script>
(function () {
  var A4_HEIGHT_PX = 1122;
  var PAGE_PAGE_BOX_PX = A4_HEIGHT_PX;
  var A4_WIDTH_PX = 794;
  var PAGE_PADDING_PX = 76;
  var FOOTER_PX = 32;

  function ready(fn) {
    if (document.readyState !== "loading") fn();
    else document.addEventListener("DOMContentLoaded", fn);
  }

  function footer(index, total) {
    var el = document.createElement("footer");
    el.className = "sheet-footer";
    el.textContent = "Page " + (index + 1) + " of " + total;
    return el;
  }

  function contentHeight(sheet) {
    var total = 0;
    for (var i = 0; i < sheet.childNodes.length; i++) {
      var child = sheet.childNodes[i];
      if (child.nodeType !== 1) continue;
      var style = getComputedStyle(child);
      total += child.getBoundingClientRect().height;
      total += parseFloat(style.marginTop) || 0;
      total += parseFloat(style.marginBottom) || 0;
    }
    return total;
  }

  function paginate() {
    var main = document.querySelector("main");
    if (!main || main.dataset.paginated === "true") return;
    main.dataset.paginated = "true";

    var nodes = Array.prototype.slice.call(main.childNodes);
    var available = A4_HEIGHT_PX - PAGE_PADDING_PX * 2 - FOOTER_PX;
    var contentWidth = A4_WIDTH_PX - PAGE_PADDING_PX * 2;

    var sheets = [];
    var sheet;
    var used = 0;

    function newSheet() {
      sheet = document.createElement("section");
      sheet.className = "sheet";
      sheet.style.height = PAGE_PAGE_BOX_PX + "px";
      sheet.style.padding = PAGE_PADDING_PX + "px";
      sheets.push(sheet);
      used = 0;
    }

    newSheet();
    main.textContent = "";
    main.style.width = contentWidth + "px";
    main.style.maxWidth = "none";
    main.style.padding = "0";
    main.style.margin = "0 auto";

    main.appendChild(sheets[0]);

    for (var n = 0; n < nodes.length; n++) {
      var node = nodes[n];
      if (node.nodeType !== 1) continue;

      sheet.appendChild(node);
      var content = contentHeight(sheet);

      if (content > available && sheet.childNodes.length > 1) {
        sheet.removeChild(node);
        newSheet();
        main.appendChild(sheet);
        sheet.appendChild(node);
        content = contentHeight(sheet);
      }

      if (content > available) {
        newSheet();
        main.appendChild(sheet);
      }
      used = content;
    }

    var total = sheets.length;
    for (var i = 0; i < total; i++) {
      sheets[i].appendChild(footer(i, total));
    }
  }

  ready(function () {
    paginate();
    window.addEventListener("beforeprint", paginate);
  });
})();
</script>
`

func sheetCSS() string {
	return `
.sheet { position: relative; box-sizing: border-box; width: 210mm; margin: 0 auto; overflow: hidden; break-after: page; page-break-after: always; }
.sheet:last-child { break-after: auto; page-break-after: auto; }
.sheet-footer { position: absolute; bottom: 0; left: 0; right: 0; text-align: center; font-size: 9pt; color: #444; }
`
}
