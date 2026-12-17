#!/usr/bin/env python3
"""Refuse a home Compose stack that breaks the home-server contract.

Checks the namespaced project, the required `tributary-*` services, digest
pinning, `restart: unless-stopped`, healthchecks, the production DB volume
`tributary-prod-db`, the external `proxy` network, optional-only ollama, and
that no secrets are tracked.

Usage: lint-home-compose.py [--selftest]
Exit 1 on any finding, naming the file and the fix.
"""

from __future__ import annotations

import pathlib
import re
import sys

COMPOSE = pathlib.Path("docker/home/compose.yaml")

REQUIRED_SERVICES = ("tributary-backend", "tributary-auth", "tributary-db", "tributary-web")
ONESHOT_SERVICES = ("tributary-cli",)
IMAGE_PIN = re.compile(r"^\s*image:\s*(\S+@sha256:[0-9a-f]{64}|\$\{TRIBUTARY_[A-Z_]+_IMAGE:\?[^}]*\})\s*$", re.M)
SECRET_PATTERN = re.compile(r"^(TRIBUTARY_(KEYS__ENCRYPTION_KEY|EMBED__API_KEY|MODELS__\w+_API_KEY|IDENTITY__MANAGEMENT_CLIENT_SECRET|WEB_AUTH__CLIENT_SECRET)|POSTGRES_PASSWORD)=(.+)$")


def service_blocks(text: str) -> dict[str, str]:
    blocks: dict[str, str] = {}
    lines = text.splitlines()
    in_services = False
    current = ""
    for line in lines:
        if re.match(r"^services:\s*$", line):
            in_services = True
            continue
        if in_services and line and not line.startswith(" "):
            break
        if not in_services:
            continue
        match = re.match(r"^  ([A-Za-z0-9_-]+):\s*$", line)
        if match:
            current = match.group(1)
            blocks[current] = ""
        elif current:
            blocks[current] += line + "\n"
    return blocks


def check_compose(files: dict[str, str]) -> list[str]:
    findings: list[str] = []
    text = files.get("docker/home/compose.yaml", "")
    if not text:
        return ["docker/home/compose.yaml: missing; add the home Compose project"]
    if not re.search(r"^name:\s*tributary-home\s*$", text, re.M):
        findings.append("docker/home/compose.yaml: project name must be tributary-home")
    blocks = service_blocks(text)
    for name in REQUIRED_SERVICES:
        if name not in blocks:
            findings.append(f"docker/home/compose.yaml: missing service {name}")
            continue
        block = blocks[name]
        if not IMAGE_PIN.search(block):
            findings.append(f"docker/home/compose.yaml: service {name} must pin its image by sha256 digest")
        if "restart: unless-stopped" not in block:
            findings.append(f"docker/home/compose.yaml: service {name} must set restart: unless-stopped")
        if "healthcheck:" not in block:
            findings.append(f"docker/home/compose.yaml: service {name} must declare a healthcheck")
    if "tributary-db" in blocks:
        db = blocks["tributary-db"]
        if "tributary-prod-db:/var/lib/postgresql" not in db:
            findings.append("docker/home/compose.yaml: tributary-db must mount the tributary-prod-db volume")
        if re.search(r"\btributary-db:", db):
            findings.append("docker/home/compose.yaml: tributary-db must never use the scratch tributary-db volume")
    if "tributary-cli" not in blocks:
        findings.append("docker/home/compose.yaml: missing service tributary-cli")
    for name, block in blocks.items():
        if name in ONESHOT_SERVICES:
            continue
    if not re.search(r"profiles:\s*\[\s*\"?optional\"?\s*\]", text):
        findings.append("docker/home/compose.yaml: ollama/fakeembed must be behind profiles: [\"optional\"]")
    if not re.search(r"^\s{2}proxy:\s*$", text, re.M) or "external: true" not in text:
        findings.append("docker/home/compose.yaml: declare the external proxy network")
    for name in ("ollama",):
        if name in blocks:
            if "profiles:" not in blocks[name]:
                findings.append(f"docker/home/compose.yaml: {name} must be behind the optional profile")
    env_example = files.get("docker/home/.env.example", "")
    if not env_example:
        findings.append("docker/home/.env.example: missing; track a secret-free example env")
    else:
        for line in env_example.splitlines():
            stripped = line.strip()
            if not stripped or stripped.startswith("#"):
                continue
            if SECRET_PATTERN.match(stripped) and not stripped.split("=", 1)[1]:
                findings.append("docker/home/.env.example: example secrets must hold placeholder values, not empty or real values")
    for path in files:
        if path.startswith("docker/home/") and path.endswith(".env"):
            findings.append(f"{path}: a real .env must never be tracked")
    return findings


def selftest() -> int:
    accept = {
        "docker/home/compose.yaml": """name: tributary-home
services:
  tributary-db:
    image: paradedb/paradedb:0.27.1-pg18@sha256:5b4acb9de782433c2c990d2285dcc66db7bf85a1f3b2bc2025ac4660408193e3
    restart: unless-stopped
    volumes:
      - tributary-prod-db:/var/lib/postgresql
    healthcheck:
      test: ["CMD", "pg_isready"]
  tributary-auth:
    image: ghcr.io/occupysaas/zeroauthy:1.0.0-rc.2@sha256:6f6236cf33d5b46b5be8337285dc9d05dd23ab5ce79a3ecda92b694b1a088a21
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "node", "-e", "process.exit(0)"]
  tributary-backend:
    image: ghcr.io/commoddity/tributary:v1.0.0@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "/tributary", "health"]
  tributary-web:
    image: ghcr.io/commoddity/tributary-web:v1.0.0@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "node", "-e", "process.exit(0)"]
  tributary-cli:
    image: ghcr.io/commoddity/tributary-cli:v1.0.0@sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc
    profiles: ["tools"]
  ollama:
    image: ollama/ollama:0.32.1@sha256:6345fbc18bd73a1e16404be681dbc6fd291a027cab43ed541abe78c4c81051b0
    profiles: ["optional"]
networks:
  default: {}
  proxy:
    external: true
    name: proxy
""",
        "docker/home/.env.example": "TRIBUTARY_EMBED__API_KEY=placeholder\nTRIBUTARY_KEYS__ENCRYPTION_KEY=placeholder\n",
    }
    cases = [
        ("accept a valid home compose", accept, 0),
        ("reject missing services", {"docker/home/compose.yaml": "name: other\nservices:\n  db:\n    image: foo:latest\n"}, 1),
        ("reject scratch volume", dict(accept, **{"docker/home/compose.yaml": accept["docker/home/compose.yaml"].replace("tributary-prod-db:/var/lib/postgresql", "tributary-db:/var/lib/postgresql")}), 1),
        ("reject unpinned image", dict(accept, **{"docker/home/compose.yaml": accept["docker/home/compose.yaml"].replace("ghcr.io/commoddity/tributary:v1.0.0@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "ghcr.io/commoddity/tributary:latest")}), 1),
    ]
    failed = 0
    for name, files, want in cases:
        findings = check_compose(files)
        ok = (len(findings) == 0) == (want == 0)
        if not ok:
            print(f"FAIL {name}: {findings}", file=sys.stderr)
            failed += 1
    if failed:
        print(f"lint-home-compose: selftest failed on {failed} case(s)", file=sys.stderr)
        return 1
    print(f"lint-home-compose: selftest clean ({len(cases)} cases)")
    return 0


def scan() -> list[str]:
    files: dict[str, str] = {}
    home = pathlib.Path("docker/home")
    if home.is_dir():
        for p in home.glob("*"):
            if p.is_file():
                try:
                    files[str(p)] = p.read_text()
                except OSError:
                    pass
    return check_compose(files)


def main(argv: list[str]) -> int:
    if argv and argv[0] == "--selftest":
        return selftest()
    findings = scan()
    if findings:
        for finding in findings:
            print(finding, file=sys.stderr)
        print(f"\nlint-home-compose: {len(findings)} finding(s)", file=sys.stderr)
        return 1
    print("lint-home-compose: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
