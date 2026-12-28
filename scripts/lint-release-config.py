#!/usr/bin/env python3
"""Refuse a workflow or release config that breaks the release contract.

Checks every workflow action is pinned by full SHA with a version comment,
workflow permissions stay read-only, only GITHUB_TOKEN reaches a step, no API
key env reaches a workflow, and the PR-title and release setup has the agreed
shape. Also checks the pinned semantic-release package, config and analyzer.

Usage: lint-release-config.py [--selftest]
Exit 1 on any finding, naming the file and the fix.
"""

from __future__ import annotations

import json
import pathlib
import re
import sys

WORKFLOWS = pathlib.Path(".github/workflows")
RELEASE_DIR = pathlib.Path(".github/release")

ALLOWED_TYPES = [
    "feat",
    "fix",
    "perf",
    "docs",
    "ci",
    "chore",
    "refactor",
    "test",
    "build",
    "revert",
]
TITLE_ACTION = "amannn/action-semantic-pull-request"
RELEASE_TAGS = (
    "type=semver,pattern={{version}}",
    "type=semver,pattern={{major}}.{{minor}}",
    "type=raw,value=latest",
    "type=sha,prefix=sha-",
)
SUBJECT_PATTERN = r"^(?![A-Z]).*[^.]$"

USES = re.compile(r"^\s*(?:-\s+)?uses:\s*(\S+)(?:\s+#\s*(.*?))?\s*$")
PIN = re.compile(r"@[0-9a-f]{40}$")
SECRET = re.compile(r"secrets\.([A-Za-z0-9_]+)")
API_KEY = re.compile(r"\b[A-Z0-9_]*API_KEY\b")
TOP_KEY = re.compile(r"^([A-Za-z_][A-Za-z0-9_-]*):")
JOB = re.compile(r"^  ([A-Za-z0-9_-]+):\s*$")


def indented(lines: list[str], start: int) -> list[str]:
    out: list[str] = []
    for line in lines[start + 1:]:
        if not line.strip() or line.startswith(" "):
            out.append(line)
        else:
            break
    return out


def top_blocks(text: str) -> dict[str, list[str]]:
    lines = text.splitlines()
    blocks: dict[str, list[str]] = {}
    for i, line in enumerate(lines):
        match = TOP_KEY.match(line)
        if match:
            blocks[match.group(1)] = indented(lines, i)
    return blocks


def jobs(text: str) -> dict[str, list[str]]:
    lines = text.splitlines()
    out: dict[str, list[str]] = {}
    in_jobs = False
    current = ""
    for line in lines:
        if line.startswith("jobs:"):
            in_jobs = True
            continue
        if in_jobs and line and not line.startswith(" "):
            break
        if not in_jobs:
            continue
        match = JOB.match(line)
        if match:
            current = match.group(1)
            out[current] = []
        elif current:
            out[current].append(line)
    return out


def check_pins(text: str, rel: str) -> list[str]:
    findings: list[str] = []
    for line in text.splitlines():
        match = USES.match(line)
        if not match:
            continue
        ref, comment = match.group(1), (match.group(2) or "").strip()
        at = ref.find("@")
        if at < 0 or not PIN.search(ref[at:]):
            findings.append(f"{rel}: {ref} is not pinned to a full 40-character SHA")
            continue
        ref_comment = comment or (line.split("#", 1)[1].strip() if "#" in line else "")
        if not ref_comment.startswith("v"):
            findings.append(f"{rel}: {ref} needs a same-line # v<tag> comment")
    return findings


def check_permissions(text: str, rel: str) -> list[str]:
    blocks = top_blocks(text)
    if "permissions" not in blocks:
        return [f"{rel}: add top-level permissions: contents: read"]
    body = "\n".join(blocks["permissions"])
    findings: list[str] = []
    if not re.search(r"(?m)^\s+contents:\s*read\s*$", body):
        findings.append(f"{rel}: top-level permissions must include contents: read")
    if re.search(r"(?m)^\s+[A-Za-z_-]+:\s*write\s*$", body):
        findings.append(f"{rel}: top-level permissions must stay read-only")
    return findings


def check_secrets(text: str, rel: str) -> list[str]:
    findings: list[str] = []
    for name in sorted(set(SECRET.findall(text))):
        if name != "GITHUB_TOKEN":
            findings.append(
                f"{rel}: secrets.{name} is forbidden; only secrets.GITHUB_TOKEN is allowed"
            )
    return findings


def check_api_keys(text: str, rel: str) -> list[str]:
    findings: list[str] = []
    for number, line in enumerate(text.splitlines(), 1):
        if line.lstrip().startswith("#"):
            continue
        for name in API_KEY.findall(line):
            findings.append(
                f"{rel}:{number}: {name} in a workflow; workflows call no paid API"
            )
    return findings


def check_pr_title(ci_text: str) -> list[str]:
    findings: list[str] = []
    pr_jobs = jobs(ci_text)
    block = pr_jobs.get("pr-title")
    if block is None:
        return ["ci.yml: add the pr-title job"]
    body = "\n".join(block)
    condition = "\n".join(l for l in block if "if:" in l)
    if "pull_request" not in condition:
        findings.append("ci.yml: the pr-title job must run on pull_request only")
    uses_lines = [l for l in block if "uses:" in l and TITLE_ACTION in l]
    if not uses_lines:
        findings.append(f"ci.yml: the pr-title job must use {TITLE_ACTION} pinned by SHA")
    else:
        line = uses_lines[0].strip()
        if not re.search(rf"{re.escape(TITLE_ACTION)}@[0-9a-f]{{40}}\s+#\s*v\S+$", line):
            findings.append(
                f"ci.yml: {TITLE_ACTION} must be pinned by a full SHA with a # v<tag> comment"
            )
    for kind in ALLOWED_TYPES:
        if not re.search(rf"(?m)^\s+-?\s*{kind}\s*$", body):
            findings.append(f"ci.yml: pr-title types must include {kind}")
    if SUBJECT_PATTERN not in body and SUBJECT_PATTERN not in body.replace(" ", ""):
        findings.append(
            "ci.yml: pr-title subjectPattern must refuse uppercase start and a trailing period"
        )
    if "ignoreLabels:" not in body or "dependencies" not in body:
        findings.append(
            "ci.yml: pr-title must ignore the dependencies label so Dependabot titles pass"
        )
    return findings


def check_release_workflow(text: str) -> list[str]:
    findings: list[str] = []
    blocks = top_blocks(text)
    trigger = "\n".join(blocks.get("on", []))
    if not re.search(r"(?m)^\s+push:", trigger):
        findings.append("release.yml: trigger on push to main")
    if "main" not in trigger or "branches" not in trigger:
        findings.append("release.yml: push trigger must name the main branch")
    rel_jobs = jobs(text)
    block = rel_jobs.get("version")
    if block is None:
        findings.append("release.yml: add the version job")
    else:
        body = "\n".join(block)
        if not re.search(r"(?m)^\s+permissions:", body):
            findings.append("release.yml: the version job needs job-level permissions")
        if not re.search(r"(?m)^\s+contents:\s*write\s*$", body):
            findings.append(
                "release.yml: the version job needs contents: write for the tag and release"
            )
        if "fetch-depth: 0" not in body:
            findings.append("release.yml: the version job must fetch the full history and tags")
        if "yarn --cwd .github/release release" not in body:
            findings.append("release.yml: the version job must run the pinned release script")
        if "v0.0.0" not in body:
            findings.append(
                "release.yml: the version job must create the v0.0.0 baseline when no tag exists"
            )
    findings.extend(check_release_artifacts(text, rel_jobs))
    findings.extend(check_permissions(text, "release.yml"))
    findings.extend(check_secrets(text, "release.yml"))
    findings.extend(check_api_keys(text, "release.yml"))
    findings.extend(check_pins(text, "release.yml"))
    return findings


def check_release_artifacts(text: str, rel_jobs: dict[str, list[str]]) -> list[str]:
    findings: list[str] = []
    binaries = rel_jobs.get("binaries")
    if binaries is None:
        findings.append("release.yml: add the binaries job")
    else:
        body = "\n".join(binaries)
        if "goreleaser-action" not in body:
            findings.append("release.yml: the binaries job must run GoReleaser")
        if "needs.version.outputs.released" not in body:
            findings.append("release.yml: the binaries job must run only when a version was released")
        if "--single-target" in body:
            findings.append(
                "release.yml: one runner cross-compiles every target, so --single-target would drop three of them"
            )
        if "GOOS:" in body or "GOARCH:" in body:
            findings.append(
                "release.yml: the binaries job must not pin GOOS/GOARCH, or it builds one target instead of all four"
            )
        if "goos: linux" in body or "goarch: amd64" in body:
            findings.append("release.yml: the binaries job must not matrix the targets; GoReleaser builds them all")
        if "gh release upload" in body:
            findings.append("release.yml: the binaries job must not upload the GitHub Release; binaries-publish does that")
        if "dist/tributary_*" in body or "dist/tributary-cli_*" in body:
            findings.append(
                "release.yml: do not glob dist/tributary_* (it matches build directories); "
                "upload flat copies mapped from dist/artifacts.json"
            )
        if "dist/artifacts.json" not in body:
            findings.append(
                "release.yml: the binaries job must map uploadable binaries by name from dist/artifacts.json"
            )
        if 'extra.Format == "binary"' in body:
            findings.append(
                "release.yml: goreleaser build artifacts have no extra.Format; select type Binary and name the published files"
            )
        if "if-no-files-found: error" not in body:
            findings.append("release.yml: the binaries job must fail when a target uploads no files")
        if "actions/upload-artifact@" not in body:
            findings.append("release.yml: the binaries job must upload each target as an artifact")
    publish = rel_jobs.get("binaries-publish")
    if publish is None:
        findings.append("release.yml: add the binaries-publish job")
    else:
        body = "\n".join(publish)
        if "needs.version.outputs.released" not in body:
            findings.append("release.yml: the binaries-publish job must run only when a version was released")
        if "name: binaries" not in body:
            findings.append("release.yml: the binaries-publish job must download the binaries artifact")
        if "gh release upload" not in body:
            findings.append("release.yml: the binaries-publish job must upload assets to the GitHub Release")
        if "--repo" not in body:
            findings.append("release.yml: the binaries-publish job must pass --repo so gh does not need a git checkout")
        if "sha256sum" not in body or "checksums.txt" not in body:
            findings.append("release.yml: the binaries-publish job must write checksums.txt")
        if "contents: write" not in body:
            findings.append("release.yml: the binaries-publish job needs contents: write")
    images = rel_jobs.get("images")
    if images is None:
        findings.append("release.yml: add the images job")
    else:
        body = "\n".join(images)
        for image in ("ghcr.io/commoddity/tributary", "tributary-web"):
            if image not in body:
                findings.append(f"release.yml: the images job must publish {image}")
        for tag in RELEASE_TAGS:
            if tag not in text:
                findings.append(f"release.yml: a release must still publish the tag {tag}")
        # A single multi-platform build or a per-architecture matrix both ship two
        # architectures; what matters is that neither is silently dropped.
        if not ("linux/amd64" in body and "linux/arm64" in body):
            findings.append("release.yml: the images job must build linux/amd64 and linux/arm64")
        if "docker/login-action" not in body:
            findings.append("release.yml: the images job must log in to ghcr.io")
        for perm in ("packages: write", "attestations: write", "id-token: write"):
            if perm not in body:
                findings.append(f"release.yml: the images job needs {perm}")
        if "provenance" not in body or "sbom" not in body:
            findings.append("release.yml: the images job must attest provenance and SBOM")
        if "VERSION=" not in body:
            findings.append("release.yml: the images job must pass the VERSION build arg")
        if "docker/cli.Dockerfile" in body:
            findings.append("release.yml: the CLI is published as a host binary, not a container image; remove docker/cli.Dockerfile from the images job")
        if "digests/${{ matrix.name }}-${{ matrix.arch.platform }}" in body or "digest-${{ matrix.name }}-${{ matrix.arch.platform }}" in body:
            findings.append("release.yml: a digest path or artifact name must not interpolate matrix.arch.platform, whose slash makes a nested file GitHub cannot upload")
        if "arch:" in body and "name: [tributary, tributary-web]" not in body:
            findings.append("release.yml: the images job must matrix name beside arch, or include overwrites every architecture with the last image")
    merge = rel_jobs.get("merge")
    if merge is None:
        findings.append("release.yml: add the merge job")
    else:
        body = "\n".join(merge)
        if "actions/checkout@" not in body:
            findings.append("release.yml: the merge job must check out the repository before docker/metadata-action reads git tags")
        if "fetch-depth: 0" not in body:
            findings.append("release.yml: the merge job must fetch tags so metadata-action can name the release")
        if "pattern: digest-${{ matrix.name }}-*" in body:
            findings.append("release.yml: the merge job must not download digest-${{ matrix.name }}-*, which also matches digest-tributary-web-*")
        if "pattern: digest-${{ matrix.name }}-linux-*" not in body:
            findings.append("release.yml: the merge job must download digest-${{ matrix.name }}-linux-* so each image keeps its own architecture digests")
        if "toJSON(steps.meta.outputs.json)" in body:
            findings.append("release.yml: the merge job must read metadata JSON from the environment, not interpolate it into the shell")
        if "META_JSON:" not in body:
            findings.append("release.yml: the merge job must pass metadata JSON through META_JSON")
    digests = rel_jobs.get("digests")
    if digests is None:
        findings.append("release.yml: add the digests job")
    else:
        body = "\n".join(digests)
        if "needs.merge" not in body and "merge" not in body:
            findings.append("release.yml: the digests job must depend on the merge job")
        if "$GITHUB_STEP_SUMMARY" not in body:
            findings.append("release.yml: the digests job must write the job summary")
        if "release" not in body:
            findings.append("release.yml: the digests job must append to the release body")
        if "sha256:" not in body and "digests/" not in body:
            findings.append("release.yml: the digests job must record sha256 manifest-list digests")
    return findings


def check_release_assets(files: dict[str, str]) -> list[str]:
    findings: list[str] = []
    goreleaser = files.get(".goreleaser.yaml", "")
    if not goreleaser:
        findings.append(".goreleaser.yaml: missing; publish host binaries and checksums")
    else:
        for needle, message in [
            ("version: 2", "must declare version: 2"),
            ("release:\n  disable: true", "must disable GoReleaser's GitHub release"),            ("tributary-cli", "must build tributary-cli"),
            ("cmd/tributary-cli", "must build ./cmd/tributary-cli"),
            ("linux", "must target linux"),
            ("darwin", "must target darwin"),
            ("amd64", "must target amd64"),
            ("arm64", "must target arm64"),
            ("checksum", "must emit checksums"),
            ("buildinfo.version", "must stamp the release version"),
        ]:
            if needle not in goreleaser:
                findings.append(f".goreleaser.yaml: {message}")
    if "docker/cli.Dockerfile" in files:
        findings.append("docker/cli.Dockerfile: the CLI is published as a host binary, not a container image")
    dependabot = files.get(".github/dependabot.yml", "")
    docker_dirs = re.findall(
        r"package-ecosystem:\s*\"?docker\"?[\s\S]{0,200}?directory:\s*\"?([^\s\"]+)",
        dependabot,
    )
    if sorted(docker_dirs) != ["/docker/auth", "/docker/compose", "/docker/deploy"]:
        findings.append(
            ".github/dependabot.yml: watch docker images in /docker/compose, /docker/auth and /docker/deploy only"
        )
    if dependabot.count("dependencies") < len(re.findall(r"package-ecosystem:", dependabot)):
        findings.append(
            ".github/dependabot.yml: label every ecosystem dependencies so pr-title ignores its PRs"
        )
    auto_merge = files.get(".github/workflows/dependabot-auto-merge.yml", "")
    if not auto_merge:
        findings.append(
            ".github/workflows/dependabot-auto-merge.yml: missing; auto-merge safe Dependabot PRs"
        )
    else:
        for needle, message in [
            ("pull_request", "must trigger on pull_request"),
            ("dependabot/fetch-metadata", "must use dependabot/fetch-metadata"),
            ("gh pr merge --auto", "must enable auto-merge with gh pr merge --auto"),
            ("version-update:semver-patch", "must auto-merge semver-patch updates"),
            ("version-update:semver-minor", "must auto-merge semver-minor updates"),
        ]:
            if needle not in auto_merge:
                findings.append(f".github/workflows/dependabot-auto-merge.yml: {message}")
    return findings


def check_release_setup(files: dict[str, str]) -> list[str]:
    findings: list[str] = []
    pkg_path = str(RELEASE_DIR / "package.json")
    if pkg_path not in files:
        return [f"{pkg_path}: missing; pin semantic-release with Yarn 4"]
    try:
        pkg = json.loads(files[pkg_path])
    except json.JSONDecodeError as exc:
        return [f"{pkg_path}: invalid JSON: {exc}"]
    manager = str(pkg.get("packageManager", ""))
    if not re.match(r"^yarn@4\.", manager):
        findings.append(f"{pkg_path}: packageManager must pin yarn@4")
    if pkg.get("engines", {}).get("node") != ">=24":
        findings.append(f"{pkg_path}: engines.node must be >=24")
    deps = pkg.get("dependencies", {})
    pins = {
        "semantic-release": r"^25\.",
        "@semantic-release/github": r"^12\.",
        "@semantic-release/release-notes-generator": r"^14\.",
    }
    for name, pattern in pins.items():
        version = str(deps.get(name, ""))
        if not re.match(pattern, version):
            findings.append(
                f"{pkg_path}: pin {name} to a compatible major (got {version or 'missing'})"
            )
    if pkg.get("scripts", {}).get("release") != "semantic-release":
        findings.append(f"{pkg_path}: scripts.release must run semantic-release")
    lock = str(RELEASE_DIR / "yarn.lock")
    if not files.get(lock, "").strip():
        findings.append(f"{lock}: commit the Yarn lockfile")
    yarnrc = str(RELEASE_DIR / ".yarnrc.yml")
    if "nodeLinker: node-modules" not in files.get(yarnrc, ""):
        findings.append(f"{yarnrc}: set nodeLinker: node-modules")
    config_path = str(RELEASE_DIR / "release.config.mjs")
    config = files.get(config_path, "")
    if not config:
        findings.append(f"{config_path}: missing")
    else:
        if "'main'" not in config and '"main"' not in config:
            findings.append(f"{config_path}: branches must include main")
        if "tagFormat" not in config or "v${version}" not in config:
            findings.append(f"{config_path}: tagFormat must be v${{version}}")
        if "./analyzer.mjs" not in config:
            findings.append(f"{config_path}: plugins must include ./analyzer.mjs")
        if "@semantic-release/github" not in config:
            findings.append(f"{config_path}: plugins must include @semantic-release/github")
        if "@semantic-release/commit-analyzer" in config:
            findings.append(
                f"{config_path}: the custom analyzer replaces @semantic-release/commit-analyzer"
            )
    analyzer_path = str(RELEASE_DIR / "analyzer.mjs")
    analyzer = files.get(analyzer_path, "")
    if not analyzer:
        findings.append(f"{analyzer_path}: missing")
    else:
        if "analyzeCommits" not in analyzer:
            findings.append(f"{analyzer_path}: must export analyzeCommits")
        if "BREAKING" not in analyzer or "CHANGE" not in analyzer:
            findings.append(f"{analyzer_path}: must detect a BREAKING CHANGE note")
        if "feat" not in analyzer or "minor" not in analyzer or "major" not in analyzer:
            findings.append(f"{analyzer_path}: must map feat to minor and breaking to major")
        if "patch" not in analyzer:
            findings.append(f"{analyzer_path}: must map other conventional types to patch")
        if "skip release" not in analyzer:
            findings.append(f"{analyzer_path}: must honour the [skip release] token")
        if "Bump" not in analyzer:
            findings.append(f"{analyzer_path}: must ignore Dependabot Bump commits")
        if "deps" not in analyzer:
            findings.append(f"{analyzer_path}: must ignore chore(deps) and build(deps) commits")
    return findings


def scan() -> list[str]:
    findings: list[str] = []
    if not WORKFLOWS.is_dir():
        return [f"{WORKFLOWS}: directory missing"]
    for path in sorted(WORKFLOWS.glob("*.yml")):
        text = path.read_text(encoding="utf-8")
        rel = str(path)
        findings.extend(check_pins(text, rel))
        findings.extend(check_permissions(text, rel))
        findings.extend(check_secrets(text, rel))
        findings.extend(check_api_keys(text, rel))
    ci = WORKFLOWS / "ci.yml"
    if not ci.is_file():
        findings.append(f"{ci}: missing")
    else:
        findings.extend(check_pr_title(ci.read_text(encoding="utf-8")))
    release = WORKFLOWS / "release.yml"
    if not release.is_file():
        findings.append(f"{release}: missing; add the release workflow")
    else:
        findings.extend(check_release_workflow(release.read_text(encoding="utf-8")))
    files: dict[str, str] = {}
    if RELEASE_DIR.is_dir():
        for path in sorted(RELEASE_DIR.iterdir()):
            if path.is_file():
                files[str(path)] = path.read_text(encoding="utf-8")
    findings.extend(check_release_setup(files))
    for extra in (
        ".goreleaser.yaml",
        "docker/cli.Dockerfile",
        ".github/dependabot.yml",
        ".github/workflows/dependabot-auto-merge.yml",
    ):
        path = pathlib.Path(extra)
        if path.is_file():
            files[extra] = path.read_text(encoding="utf-8")
    findings.extend(check_release_assets(files))
    return findings


PINNED = "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1"
BAD_PIN = "actions/checkout@v7"


def selftest() -> int:
    cases: list[tuple[str, list[str], int]] = []
    accept_ci = f"""name: ci
on:
  pull_request:
permissions:
  contents: read
jobs:
  pr-title:
    if: github.event_name == 'pull_request'
    runs-on: ubuntu-latest
    steps:
      - uses: {PINNED}
      - uses: {TITLE_ACTION}@66e72920af32222769c386d81f89656ebcb6d6d5 # v6.1.4
        with:
          types: |
            feat
            fix
            perf
            docs
            ci
            chore
            refactor
            test
            build
            revert
          subjectPattern: '{SUBJECT_PATTERN}'
          ignoreLabels: |
            dependencies
"""
    cases.append(("accept a valid ci workflow", check_pr_title(accept_ci) + check_permissions(accept_ci, "ci.yml"), 0))
    cases.append(("reject a missing pr-title job", check_pr_title("jobs:\n  lint:\n"), 1))
    cases.append(("reject an unpinned action", check_pins("uses: " + BAD_PIN, "ci.yml"), 1))
    cases.append(("reject a pin without a tag comment", check_pins("uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1", "ci.yml"), 1))
    cases.append(("accept a SHA pin with a tag comment", check_pins(f"uses: {PINNED}", "ci.yml"), 0))
    cases.append(("reject missing top permissions", check_permissions("name: x\n", "x.yml"), 1))
    cases.append(("reject top-level write", check_permissions("permissions:\n  contents: read\n  packages: write\n", "x.yml"), 1))
    cases.append(("accept read-only top permissions", check_permissions("permissions:\n  contents: read\n", "x.yml"), 0))
    cases.append(("reject another secret", check_secrets("token: ${{ secrets.EMBED_API_KEY }}", "x.yml"), 1))
    cases.append(("accept GITHUB_TOKEN", check_secrets("token: ${{ secrets.GITHUB_TOKEN }}", "x.yml"), 0))
    cases.append(("reject an API key env", check_api_keys("env:\n  EMBED_API_KEY: x\n", "x.yml"), 1))
    accept_release = f"""name: release
on:
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  version:
    runs-on: ubuntu-latest
    permissions:
      contents: write
    steps:
      - uses: {PINNED}
        with:
          fetch-depth: 0
      - run: yarn --cwd .github/release release
      - run: test -n "$(git tag --list 'v0.0.0')"
  binaries:
    needs: version
    if: needs.version.outputs.released == 'true'
    permissions:
      contents: read
    steps:
      - uses: goreleaser/goreleaser-action@a4f02ab5355a589de60d917a659ce617ed19b3de # v7.3.0
        with:
          args: build --clean
      - run: echo linux darwin amd64 arm64
      - run: jq -r '.[] | select(.type == "Binary") | [.path, .extra.Binary, .goos, .goarch] | @tsv' dist/artifacts.json
      - uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
        with:
          name: binaries
          if-no-files-found: error
  binaries-publish:
    needs: [version, binaries]
    if: needs.version.outputs.released == 'true'
    permissions:
      contents: write
    steps:
      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: binaries
      - run: sha256sum tributary_* tributary-cli_* > checksums.txt
      - run: gh release upload "$TAG" upload/* --repo "$REPOSITORY"
  images:
    needs: version
    permissions:
      contents: read
      packages: write
      attestations: write
      id-token: write
    steps:
      - uses: docker/login-action@8aa5831fb8d48d8f76594c7ddde61ae58019f550 # v4.8.0
      - uses: docker/metadata-action@dc802804100637a589fabce1cb79ff13a1411302 # v6.2.0
        with:
          images: ghcr.io/commoddity/tributary
          tags: |
            type=semver,pattern={{{{version}}}}
            type=semver,pattern={{{{major}}}}.{{{{minor}}}}
            type=raw,value=latest
            type=sha,prefix=sha-
      - uses: docker/build-push-action@c3c9e263c25d99ce0380d002d59b67737d91b0dc # v7.4.0
        with:
          platforms: linux/amd64,linux/arm64
          build-args: VERSION=${{ needs.version.outputs.version }}
          provenance: true
          sbom: true
      - run: echo ghcr.io/commoddity/tributary-web
  merge:
    needs: [version, images]
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          fetch-depth: 0
      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          pattern: digest-${{{{ matrix.name }}}}-linux-*
        env:
          META_JSON: ${{{{ steps.meta.outputs.json }}}}
  digests:
    needs: [version, merge]
    permissions:
      contents: write
    steps:
      - run: echo "ghcr.io/commoddity/tributary sha256:abc" >> "$GITHUB_STEP_SUMMARY"
      - run: gh release edit "$TAG" --notes "sha256:abc"
"""
    cases.append(("accept a valid release workflow", check_release_workflow(accept_release), 0))
    # A per-architecture matrix passes by naming both platforms somewhere, and a
    # release that quietly dropped arm64 is still refused.
    cases.append((
        "accept a per-architecture image matrix",
        check_release_workflow(accept_release.replace(
            "platforms: linux/amd64,linux/arm64",
            "platforms: ${{ matrix.arch.platform }}",
        ).replace(
            "          images: ghcr.io/commoddity/tributary",
            "          images: ghcr.io/commoddity/tributary\n            name: [tributary, tributary-web]\n            arch:\n              - platform: linux/amd64\n              - platform: linux/arm64",
        )),
        0,
    ))
    cases.append((
        "reject an images job that dropped arm64",
        check_release_workflow(accept_release.replace("linux/amd64,linux/arm64", "linux/amd64")),
        1,
    ))
    cases.append((
        "reject a release that dropped a tag rule",
        check_release_workflow(accept_release.replace("            type=raw,value=latest\n", "")),
        1,
    ))
    cases.append((
        "reject a digest path that interpolates the platform slash",
        check_release_workflow(accept_release.replace(
            "      - run: echo ghcr.io/commoddity/tributary-web\n",
            "      - run: echo ghcr.io/commoddity/tributary-web\n"
            '      - run: echo "${{ steps.build.outputs.digest }}" > "digests/${{ matrix.name }}-${{ matrix.arch.platform }}.txt"\n',
        )),
        1,
    ))
    cases.append((
        "reject an images matrix that lists arch without name",
        check_release_workflow(accept_release.replace(
            "platforms: linux/amd64,linux/arm64",
            "platforms: ${{ matrix.arch.platform }}",
        ).replace(
            "          images: ghcr.io/commoddity/tributary",
            "          images: ghcr.io/commoddity/tributary\n            arch:\n              - platform: linux/amd64\n              - platform: linux/arm64",
        )),
        1,
    ))
    cases.append((
        "reject a merge job that never checks out",
        check_release_workflow(accept_release.replace(
            "      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n        with:\n          fetch-depth: 0\n      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2\n",
            "      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2\n",
        )),
        1,
    ))
    cases.append((
        "reject a merge download that matches the other image",
        check_release_workflow(accept_release.replace(
            "pattern: digest-${{ matrix.name }}-linux-*",
            "pattern: digest-${{ matrix.name }}-*",
        )),
        1,
    ))
    cases.append((
        "reject a merge job that interpolates metadata JSON into the shell",
        check_release_workflow(accept_release.replace(
            "          META_JSON: ${{ steps.meta.outputs.json }}",
            "          META_JSON: ${{ toJSON(steps.meta.outputs.json) }}",
        )),
        1,
    ))
    cases.append((
        "reject a binaries job that pins one target on one runner",
        check_release_workflow(accept_release.replace(
            "args: build --clean\n",
            "args: build --clean --single-target\n",
        )),
        1,
    ))
    cases.append((
        "reject a binaries job that pins GOOS so it builds one target",
        check_release_workflow(accept_release.replace(
            "      - run: echo linux darwin amd64 arm64\n",
            "      - run: echo linux darwin amd64 arm64\n        env:\n          GOOS: linux\n",
        )),
        1,
    ))
    cases.append((
        "reject a binaries-publish job that lets gh infer the repository from git",
        check_release_workflow(accept_release.replace(
            'gh release upload "$TAG" upload/* --repo "$REPOSITORY"',
            'gh release upload "$TAG" upload/*',
        )),
        1,
    ))
    cases.append((
        "reject a binaries job that requires archive Format metadata",
        check_release_workflow(accept_release.replace(
            'select(.type == "Binary")',
            'select(.type == "Binary" and .extra.Format == "binary")',
        )),
        1,
    ))
    cases.append(("reject a missing version job", check_release_workflow("on:\n  push:\n    branches: [main]\npermissions:\n  contents: read\njobs:\n  other:\n"), 1))
    case_files = {
        ".github/release/package.json": json.dumps({
            "private": True,
            "packageManager": "yarn@4.19.0",
            "engines": {"node": ">=24"},
            "scripts": {"release": "semantic-release"},
            "dependencies": {
                "semantic-release": "25.0.9",
                "@semantic-release/github": "12.0.11",
                "@semantic-release/release-notes-generator": "14.1.1",
            },
        }),
        ".github/release/yarn.lock": "# yarn lockfile\n",
        ".github/release/.yarnrc.yml": "nodeLinker: node-modules\n",
        ".github/release/release.config.mjs": "export default {branches: ['main'], tagFormat: 'v${version}', plugins: ['./analyzer.mjs', '@semantic-release/release-notes-generator', '@semantic-release/github']};",
        ".github/release/analyzer.mjs": "export async function analyzeCommits(pluginConfig, context) { /* feat minor BREAKING CHANGE major patch [skip release] Bump (deps) */ }",
    }
    cases.append(("accept a valid release setup", check_release_setup(case_files), 0))
    bad_hub = dict(case_files)
    bad_hub[".github/release/package.json"] = json.dumps({"packageManager": "npm@10", "engines": {"node": ">=26"}, "dependencies": {}})
    cases.append(("reject an incompatible release setup", check_release_setup(bad_hub), 1))
    cases.append(("accept GoReleaser and CLI assets", check_release_assets({
        ".goreleaser.yaml": "version: 2\nrelease:\n  disable: true\nbuilds:\n  - binary: tributary\n    main: ./cmd/tributary\n    goos: [linux, darwin]\n    goarch: [amd64, arm64]\n  - binary: tributary-cli\n    main: ./cmd/tributary-cli\n    goos: [linux, darwin]\n    goarch: [amd64, arm64]\n    ldflags: [-X github.com/commoddity/tributary/backend/buildinfo.version={{.Version}}]\nchecksum:\n  name_template: checksums.txt\n",
        ".github/dependabot.yml": "- package-ecosystem: \"docker\"\n  directory: \"/docker/compose\"\n  labels:\n    - dependencies\n- package-ecosystem: \"docker\"\n  directory: \"/docker/auth\"\n  labels:\n    - dependencies\n- package-ecosystem: \"docker\"\n  directory: \"/docker/deploy\"\n  labels:\n    - dependencies\n",
        ".github/workflows/dependabot-auto-merge.yml": "on: pull_request\nuses: dependabot/fetch-metadata@sha # v3.1.0\ngh pr merge --auto --squash\nversion-update:semver-patch\nversion-update:semver-minor\n",
    }), 0))
    cases.append(("reject Dependabot watching another compose dir", check_release_assets({
        ".goreleaser.yaml": "version: 2\nrelease:\n  disable: true\ntributary-cli\ncmd/tributary-cli\nlinux\ndarwin\namd64\narm64\nchecksum\nbuildinfo.version\n",
        ".github/dependabot.yml": "- package-ecosystem: \"docker\"\n  directory: \"/docker/compose\"\n  labels:\n    - dependencies\n- package-ecosystem: \"docker\"\n  directory: \"/docker/extra\"\n  labels:\n    - dependencies\n",
        ".github/workflows/dependabot-auto-merge.yml": "on: pull_request\nuses: dependabot/fetch-metadata@sha # v3.1.0\ngh pr merge --auto --squash\nversion-update:semver-patch\nversion-update:semver-minor\n",
    }), 1))
    failed = 0
    for name, findings, want_clean in cases:
        ok = (len(findings) == 0) == (want_clean == 0)
        if not ok:
            print(f"FAIL {name}: {findings}", file=sys.stderr)
            failed += 1
    if failed:
        print(f"lint-release-config: selftest failed on {failed} case(s)", file=sys.stderr)
        return 1
    print(f"lint-release-config: selftest clean ({len(cases)} cases)")
    return 0


def main(argv: list[str]) -> int:
    if argv and argv[0] == "--selftest":
        return selftest()
    findings = scan()
    if findings:
        for finding in findings:
            print(finding, file=sys.stderr)
        print(f"\nlint-release-config: {len(findings)} finding(s)", file=sys.stderr)
        return 1
    print("lint-release-config: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
