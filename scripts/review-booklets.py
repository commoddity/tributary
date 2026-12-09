#!/usr/bin/env python3
"""Turn a reader-review document into two printable booklets.

A reviewer should not have to read a 267-line Markdown file on a laptop to score three reports.
This splits the review into what a person actually needs in hand:

  1. readings.pdf      the three answers, with the question, the standard and the cited passage
  2. answer-forms.pdf  the same three, as forms with room to write, one reading per pair of pages

and a third machine-readable companion, answer-forms.md, whose headings and verdict lines match
what `tributary eval label-import` reads. The PDF is for writing on; the Markdown is for typing
into, and only the Markdown needs transcribing.

Usage:
    python3 scripts/review-booklets.py \\
        --review backend/evals/out/labelling/review.md \\
        --out-dir backend/evals/out/labelling/booklets
"""
from __future__ import annotations

import argparse
import html
import re
import shutil
import subprocess
import sys
from dataclasses import dataclass, field
from pathlib import Path

# A review document is written by evals.ReaderReviewDoc: an introduction, the rubric, then one
# "## N. question-id" section per answer, then a closing two questions.
READING_HEADING = re.compile(r"^##\s+(\d+)\.\s+(\S+)\s*$")
SECTION_HEADING = re.compile(r"^#{1,2}\s")
BLOCKQUOTE = re.compile(r"^>\s?")

# The six dimensions a reader scores, with the description the review document gives them. Read
# from that document rather than hardcoded, so a rubric change reaches the forms too.
DIMENSION_LINE = re.compile(r"^-\s+\*\*(.+?)\*\*\s+[—-]\s+(.*)$")


@dataclass
class Reading:
    number: str
    qid: str
    question: str = ""
    standard: str = ""
    answer: str = ""
    citation_title: str = ""
    citation_passage: str = ""
    dimensions: list[tuple[str, str]] = field(default_factory=list)


def parse_review(text: str) -> tuple[str, list[tuple[str, str]], list[Reading], str]:
    """Split a review document into its introduction, rubric, readings and closing."""
    lines = text.split("\n")

    intro: list[str] = []
    dims: list[tuple[str, str]] = []
    readings: list[Reading] = []
    closing: list[str] = []

    i = 0
    # Introduction: everything before the rubric, minus the title line.
    while i < len(lines) and not lines[i].startswith("## The dimensions"):
        if lines[i].strip() and not lines[i].startswith("# "):
            intro.append(lines[i])
        i += 1

    # The rubric.
    if i < len(lines):
        i += 1
        while i < len(lines) and not SECTION_HEADING.match(lines[i]):
            m = DIMENSION_LINE.match(lines[i])
            if m:
                dims.append((m.group(1).strip(), m.group(2).strip()))
            i += 1

    # The readings, until the closing section.
    current: Reading | None = None
    section = ""  # which part of the current reading we are in
    buf: list[str] = []

    def flush() -> None:
        nonlocal buf
        if current is None:
            buf = []
            return
        body = "\n".join(buf).strip()
        if section == "question":
            current.question = body
        elif section == "standard":
            current.standard = body
        elif section == "answer":
            current.answer = body
        elif section == "citation":
            current.citation_passage = body
        buf = []

    while i < len(lines):
        line = lines[i]
        m = READING_HEADING.match(line)
        if m:
            flush()
            if current is not None:
                readings.append(current)
            current = Reading(number=m.group(1), qid=m.group(2), dimensions=dims)
            section = ""
            i += 1
            continue

        if line.startswith("## Two questions about the whole thing"):
            flush()
            if current is not None:
                readings.append(current)
                current = None
            section = "closing"
            i += 1
            continue

        if current is None:
            if section == "closing" and line.strip():
                closing.append(line)
            i += 1
            continue

        low = line.lower()
        if low.startswith("**question.**"):
            flush()
            section = "question"
            buf = [line.split("**Question.**", 1)[1].strip()]
            i += 1
            continue
        if low.startswith("**what a good answer has to contain"):
            flush()
            section = "standard"
            buf = []
            i += 1
            continue
        if low.startswith("**the answer."):
            flush()
            section = "answer"
            buf = []
            i += 1
            continue
        if low.startswith("**your verdicts"):
            flush()
            section = ""
            i += 1
            continue
        if low.startswith("**one citation, to check by hand"):
            flush()
            section = "citation"
            # The title is the *emphasised* work named in this line.
            mt = re.search(r"cites\s+\*(.+?)\*\s+as", line)
            if mt:
                current.citation_title = mt.group(1)
            buf = []
            i += 1
            continue
        if low.startswith("**did it answer the question"):
            flush()
            section = ""
            i += 1
            continue
        if low.startswith("**was any of it wrong"):
            flush()
            section = ""
            i += 1
            continue
        if low.startswith("**would you use an answer like this"):
            flush()
            section = ""
            i += 1
            continue
        if line.strip() == "---":
            flush()
            section = ""
            i += 1
            continue

        if section == "citation":
            # The passage is a blockquote; its first line names nothing, the rest is the text.
            if line.startswith(">"):
                buf.append(BLOCKQUOTE.sub("", line))
            elif line.strip():
                buf.append(line)
        elif section == "answer":
            if line.startswith(">"):
                buf.append(BLOCKQUOTE.sub("", line))
            elif not line.strip():
                buf.append("")
        else:
            buf.append(line)
        i += 1

    flush()
    if current is not None:
        readings.append(current)

    return "\n".join(intro).strip(), dims, readings, "\n".join(closing).strip()


def md_to_html(text: str) -> str:
    """Render the small Markdown subset a review document contains."""
    try:
        import markdown  # type: ignore
    except ImportError:  # pragma: no cover - fallback keeps the script usable
        return "<p>" + html.escape(text).replace("\n\n", "</p><p>") + "</p>"
    return markdown.markdown(text, extensions=["extra", "sane_lists"])


PLAIN_CSS = """
@page { size: A4; margin: 20mm 18mm 22mm 18mm; }
@page :first { margin-top: 26mm; }
html { font-size: 10.5pt; }
body {
  font-family: "DejaVu Serif", Georgia, serif;
  line-height: 1.5; color: #111; margin: 0;
  text-align: left; hyphens: auto;
}
h1 { font-size: 20pt; line-height: 1.2; margin: 0 0 0.6em; page-break-before: always; }
h1.first { page-break-before: avoid; }
h2 { font-size: 14pt; margin: 1.4em 0 0.5em; page-break-after: avoid; }
h3 { font-size: 11.5pt; margin: 1.2em 0 0.4em; page-break-after: avoid; }
p { margin: 0 0 0.7em; orphans: 2; widows: 2; }
.lede { font-size: 10pt; color: #333; }
.lede p { margin-bottom: 0.55em; }
.rubric { margin: 1.2em 0; padding: 0.9em 1em; background: #f4f4f2; border-left: 3px solid #999; }
.rubric h2 { margin-top: 0; font-size: 12pt; }
.rubric ul { margin: 0; padding-left: 1.1em; }
.rubric li { margin-bottom: 0.35em; font-size: 9.5pt; }
.meta { font-size: 9pt; color: #555; margin-bottom: 1em; }
.question { font-weight: bold; font-size: 11pt; }
.standard { padding: 0.8em 1em; background: #f7f7f5; border: 1px solid #ddd; margin: 0.8em 0 1.2em; }
.standard h3, .citation h3 { margin-top: 0; }
.answer { margin: 1em 0; }
.answer h2 { font-size: 12pt; margin-top: 1.1em; }
.answer h3 { font-size: 10.5pt; }
.answer p { font-size: 9.8pt; }
.citation { margin-top: 1.6em; padding: 0.8em 1em; background: #f4f4f2; border-left: 3px solid #999; }
.citation blockquote { margin: 0.5em 0 0; font-size: 9.3pt; line-height: 1.45; }
.footer { margin-top: 2em; padding-top: 0.8em; border-top: 1px solid #ccc; font-size: 8.5pt; color: #666; }
"""

FORM_CSS = """
@page { size: A4; margin: 18mm 16mm 18mm 16mm; }
html { font-size: 10pt; }
body { font-family: "DejaVu Serif", Georgia, serif; line-height: 1.4; color: #111; margin: 0; }
h1 { font-size: 17pt; margin: 0 0 0.5em; page-break-before: always; }
h1.first { page-break-before: avoid; }
h2 { font-size: 12.5pt; margin: 1em 0 0.4em; page-break-after: avoid; }
h3 { font-size: 10pt; margin: 1em 0 0.35em; text-transform: uppercase;
     letter-spacing: 0.06em; color: #444; page-break-after: avoid; }
p { margin: 0 0 0.5em; }
.meta { font-size: 8.5pt; color: #555; }
.lede { font-size: 9pt; color: #333; margin-bottom: 1em; }
.dim { margin-bottom: 0.55em; page-break-inside: avoid; }
.dim .name { font-weight: bold; font-size: 9.3pt; }
.dim .desc { font-size: 8.2pt; color: #555; display: block; margin-bottom: 0.15em; }
.boxes { font-size: 9pt; letter-spacing: 0.02em; }
.rule { border-bottom: 1px solid #999; height: 1.05em; margin-bottom: 0.3em; }
.rule.tall { height: 3.2em; }
.rule.taller { height: 4.6em; }
.passage { font-size: 8.2pt; line-height: 1.35; color: #333; padding: 0.5em 0.7em;
           background: #f4f4f2; border-left: 3px solid #aaa; margin: 0.4em 0 0.8em;
           max-height: 60mm; overflow: hidden; }
.passage .more { font-style: italic; color: #666; }
.idbox { font-size: 8.5pt; color: #666; margin-bottom: 0.8em; }
.footer { position: fixed; bottom: 8mm; left: 0; right: 0; text-align: center;
          font-size: 7.5pt; color: #888; }
.page-break { page-break-before: always; }
"""


def readings_html(intro: str, dims: list[tuple[str, str]], readings: list[Reading],
                  closing: str, title: str, subtitle: str) -> str:
    out: list[str] = []
    out.append(f"<h1 class='first'>{html.escape(title)}</h1>")
    out.append(f"<div class='lede'>{md_to_html(intro)}</div>")

    if dims:
        out.append("<div class='rubric'><h2>What you are scoring</h2><ul>")
        for name, desc in dims:
            out.append(f"<li><strong>{html.escape(name)}</strong> — {html.escape(desc)}</li>")
        out.append("</ul></div>")

    for r in readings:
        out.append(f"<h1>{html.escape(r.qid)}</h1>")
        out.append(f"<div class='meta'>Reading {r.number} of {len(readings)} · {subtitle}</div>")
        out.append(f"<p class='question'>{html.escape(r.question)}</p>")
        out.append("<div class='standard'><h3>The standard</h3>"
                   + md_to_html(r.standard) + "</div>")
        out.append("<div class='answer'><h3>The answer</h3>" + md_to_html(r.answer) + "</div>")
        if r.citation_passage:
            out.append("<div class='citation'><h3>One citation, to check by hand</h3>")
            if r.citation_title:
                out.append(f"<p><em>{html.escape(r.citation_title)}</em> is cited. "
                           "Here it is, from the start:</p>")
            out.append("<blockquote>" + html.escape(r.citation_passage) + "</blockquote></div>")

    if closing:
        out.append("<div class='footer'>" + md_to_html(closing) + "</div>")
    return "\n".join(out)


def forms_html(readings: list[Reading], title: str) -> str:
    out: list[str] = []
    out.append(f"<h1 class='first'>{html.escape(title)}</h1>")
    out.append(
        "<div class='lede'>"
        "<p>Score each reading on the six dimensions, then answer three questions about it. "
        "Write <strong>PASS</strong> or <strong>FAIL</strong> in the box and give a reason in "
        "your own words — the reason is what makes your verdict comparable with the machine's.</p>"
        "<p><strong>\"No idea what it's on about\" is a useful reply.</strong> So is leaving a "
        "dimension blank if you genuinely cannot judge it. An unfinished line is reported as a "
        "task still to do, never counted as a pass.</p>"
        "<p>Stop wherever you like. An honest reading of one report is worth more than a tired "
        "reading of three. Each reading starts on a new page.</p>"
        "</div>")

    for r in readings:
        out.append("<div class='page-break'></div>")
        out.append(f"<h1 class='first'>{html.escape(r.qid)}</h1>")
        out.append(f"<div class='idbox'>Reading {r.number} of {len(readings)}</div>")
        out.append(f"<p class='question'><strong>Question.</strong> {html.escape(r.question)}</p>")

        if r.standard:
            out.append("<h3>The standard you are judging against</h3>")
            out.append("<div class='passage'>" + html.escape(_plain(r.standard)) + "</div>")

        out.append("<h3>Verdicts</h3>")
        for name, desc in r.dimensions:
            out.append(
                "<div class='dim'>"
                f"<span class='name'>{html.escape(name)}</span>"
                f"<span class='desc'>{html.escape(desc)}</span>"
                "<div class='boxes'>PASS &nbsp;/&nbsp; FAIL &nbsp;—&nbsp; reason:</div>"
                "<div class='rule'></div>"
                "</div>")

        if r.citation_passage:
            out.append("<h3>One citation, to check by hand</h3>")
            if r.citation_title:
                out.append(f"<p style='font-size:9pt'><em>{html.escape(r.citation_title)}</em> "
                           "is cited. Read the start of it:</p>")
            clipped = _clip(r.citation_passage, 900)
            out.append("<div class='passage'>" + html.escape(clipped) + "</div>")
            out.append("<p style='font-size:9pt'>Does that passage support the claim the answer "
                       "marks with it?</p><div class='rule'></div>")

        out.append("<h3>Did it answer the question you read above?</h3>")
        out.append("<div class='rule tall'></div>")
        out.append("<h3>Was any of it wrong, or confidently stated without support?</h3>")
        out.append("<p style='font-size:8.5pt;color:#666'>Quote the sentence if you can.</p>")
        out.append("<div class='rule taller'></div>")
        out.append("<h3>Would you use an answer like this? What would you have needed instead?</h3>")
        out.append("<div class='rule taller'></div>")

    out.append("<div class='footer'>Thank you — send the completed pages back however is easiest."
               "</div>")
    return "\n".join(out)


def forms_markdown(readings: list[Reading], title: str) -> str:
    """The same forms in the shape `tributary eval label-import` reads.

    A printed booklet has to be transcribed; this file is what the transcription goes into.
    The headings and verdict lines match the importer, so nothing has to be reshaped by hand.
    """
    out = [f"# {title}", "",
           "Type a verdict and a reason after each dash. Delete the placeholder text.",
           "Leave a line out entirely if you cannot judge it — a blank is a task to do, "
           "never a pass.", ""]
    for r in readings:
        out.append(f"## {r.number}. {r.qid}")
        out.append("")
        out.append(f"**Question.** {r.question}")
        out.append("")
        for name, _ in r.dimensions:
            out.append(f"- {name}: PASS or FAIL — (your reason, in your own words)")
        out.append("")
        if r.citation_title:
            out.append(f"**Does the cited passage support the claim marked "
                       f"\\[{r.citation_title}\\]?**")
        else:
            out.append("**Does the cited passage support the claim marked with it?**")
        out.append("")
        out.append("> ")
        out.append("")
        out.append("**Did it answer the question?**")
        out.append("")
        out.append("> ")
        out.append("")
        out.append("**Was any of it wrong, or confidently stated without support?**")
        out.append("")
        out.append("> ")
        out.append("")
        out.append("**Would you use an answer like this? What would you have needed instead?**")
        out.append("")
        out.append("> ")
        out.append("")
        out.append("---")
        out.append("")
    return "\n".join(out)


def _plain(md: str) -> str:
    """Strip the emphasis markers a standard carries, for a form where they are noise."""
    return re.sub(r"\*\*(.+?)\*\*", r"\1", md).replace("_", "")


def _clip(text: str, limit: int) -> str:
    if len(text) <= limit:
        return text
    cut = text[:limit]
    at = cut.rfind(". ")
    if at > limit // 2:
        cut = cut[: at + 1]
    return cut + "\n\n[… continues]"


def write_html(path: Path, css: str, body: str, title: str) -> None:
    path.write_text(
        "<!DOCTYPE html><html lang='en'><head><meta charset='utf-8'>"
        f"<title>{html.escape(title)}</title><style>{css}</style></head>"
        f"<body>{body}</body></html>",
        encoding="utf-8")


def to_pdf(html_path: Path, pdf_path: Path) -> bool:
    """Print an HTML file to PDF. Chromium is snap-packaged here, so it cannot see /tmp."""
    binary = shutil.which("chromium") or shutil.which("chromium-browser") or shutil.which("google-chrome")
    if not binary:
        print(f"  no chromium found; leaving {html_path.name} unprinted", file=sys.stderr)
        return False
    result = subprocess.run(
        [binary, "--headless", "--disable-gpu", "--no-sandbox", "--no-pdf-header-footer",
         f"--print-to-pdf={pdf_path}", str(html_path)],
        capture_output=True, text=True)
    if not pdf_path.exists():
        print(f"  chromium did not write {pdf_path}: {result.stderr[-400:]}", file=sys.stderr)
        return False
    return True


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__,
                                formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--review", required=True, help="the reader-review Markdown file")
    ap.add_argument("--out-dir", required=True, help="directory for the booklets")
    ap.add_argument("--title", default="Was this any use?", help="booklet title")
    args = ap.parse_args()

    review_path = Path(args.review)
    if not review_path.exists():
        print(f"no review document at {review_path}", file=sys.stderr)
        return 1
    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    intro, dims, readings, closing = parse_review(review_path.read_text(encoding="utf-8"))
    if not readings:
        print("no readings found: the document has no '## N. id' sections", file=sys.stderr)
        return 1
    print(f"parsed {len(readings)} reading(s), {len(dims)} dimension(s)")
    for r in readings:
        print(f"  {r.qid}: question={len(r.question)} standard={len(r.standard)} "
              f"answer={len(r.answer)} citation={len(r.citation_passage)}")

    readings_html_path = out_dir / "readings.html"
    forms_html_path = out_dir / "answer-forms.html"

    write_html(readings_html_path, PLAIN_CSS,
               readings_html(intro, dims, readings, closing,
                             args.title, "the answers, unmarked"),
               f"{args.title} — readings")
    write_html(forms_html_path, FORM_CSS,
               forms_html(readings, f"{args.title} — answer forms"),
               f"{args.title} — answer forms")
    (out_dir / "answer-forms.md").write_text(
        forms_markdown(readings, f"{args.title} — answer forms"), encoding="utf-8")

    ok = True
    for src, dest in ((readings_html_path, out_dir / "readings.pdf"),
                      (forms_html_path, out_dir / "answer-forms.pdf")):
        if to_pdf(src, dest):
            print(f"  wrote {dest} ({dest.stat().st_size // 1024} KiB)")
        else:
            ok = False

    print(f"\nbooklets in {out_dir}")
    print(f"  readings.pdf       read, do not write on")
    print(f"  answer-forms.pdf   write on this")
    print(f"  answer-forms.md    type into this, then: "
          f"tributary eval label-import --sheet {out_dir / 'answer-forms.md'} --out labels.yaml")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
