#!/usr/bin/env python3
"""Refuse a host-specific value in a tracked deployment file.

The private-term list can only catch a value someone remembered to add. This
check is the other net: it reads the files that describe a deployment and
requires every connection target in them to be a placeholder, a documentation
address, a loopback address or a named third-party host the deployment may
legitimately reach. It also refuses a tracked private key, by file name and by
content.

A connection target is a URL authority, an SSH target, a database or service
target in a connection string, and an IPv4 literal outside a link. A bare
`host:port` is not scanned, because a Compose service name (`api:8080`) is not a
host and scanning prose links would refuse the documentation it lives in.

Usage: check-deploy-hosts.py [--selftest]
Exit 1 on any finding, naming the file and the token.
"""

from __future__ import annotations

import ipaddress
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(".")

SCOPE_DIRS = [
    pathlib.Path("docker/deploy"),
    pathlib.Path("docs/src/content/docs/self-hosting"),
]
SCOPE_FILES = [
    pathlib.Path(".env.example"),
    pathlib.Path("planning/v0-beta/intents/F08.md"),
]
SCOPE_GLOBS = ["*.env.example", ".env.*.example"]

DOCUMENTATION_DOMAINS = (
    "example.com",
    "example.org",
    "example.net",
    "example.test",
)
PRIVATE_RANGES = (
    ipaddress.ip_network("10.0.0.0/8"),
    ipaddress.ip_network("172.16.0.0/12"),
    ipaddress.ip_network("192.168.0.0/16"),
)
DOCUMENTATION_ADDRESSES = (
    ipaddress.ip_network("192.0.2.0/24"),
    ipaddress.ip_network("198.51.100.0/24"),
    ipaddress.ip_network("203.0.113.0/24"),
)
THIRD_PARTY_HOSTS = frozenset(
    {
        "ghcr.io",
        "github.com",
        "objects.githubusercontent.com",
        "api.deepinfra.com",
        "api.voyageai.com",
        "api.deepseek.com",
    }
)
LOOPBACK_HOSTS = frozenset({"localhost", "127.0.0.1", "::1", "0.0.0.0", "host.docker.internal"})

KEY_SUFFIXES = (".pem", ".key", ".p12", ".pfx")
KEY_NAMES = re.compile(r"^id_(rsa|dsa|ecdsa|ed25519)")
KEY_HEADER = re.compile(r"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----")

URL_AUTHORITY = re.compile(r"[a-z][a-z0-9+.-]*://([^/\s\"'`]+)", re.IGNORECASE)
SSH_TARGET = re.compile(r"(?<![\w./$-])[\w.-]+@([A-Za-z0-9][A-Za-z0-9.-]*\.[A-Za-z]{2,})")
IPV4 = re.compile(r"(?<![\w.])(\d{1,3}(?:\.\d{1,3}){3})(?:/(\d{1,2}))?(?![\w.])")
MARKDOWN_LINK = re.compile(r"\]\([^)]*\)")
AUTOLINK = re.compile(r"<(?:https?|mailto):[^>]*>")


def connection_targets(text: str, prose: bool = False) -> list[str]:
    if prose:
        text = AUTOLINK.sub(" ", MARKDOWN_LINK.sub("] ", text))
    tokens = [match.group(1) for match in URL_AUTHORITY.finditer(text)]
    tokens.extend(match.group(1) for match in SSH_TARGET.finditer(text))
    for match in IPV4.finditer(text):
        prefix = match.group(2)
        tokens.append(f"{match.group(1)}/{prefix}" if prefix else match.group(1))
    return tokens


def host_of(token: str) -> str:
    host = token
    if "@" in host:
        host = host.rsplit("@", 1)[1]
    if host.startswith("["):
        host = host[1:].split("]", 1)[0]
    elif host.count(":") == 1:
        host = host.rsplit(":", 1)[0]
    return host.strip().rstrip(".").lower()


def allowed(host: str) -> bool:
    if not host:
        return True
    if "<" in host or ">" in host or "{" in host or "$" in host:
        return True
    if host in LOOPBACK_HOSTS or host in THIRD_PARTY_HOSTS:
        return True
    if "/" in host:
        try:
            network = ipaddress.ip_network(host, strict=False)
        except ValueError:
            return False
        if network.is_loopback or network.is_private or network.is_link_local:
            return True
        return any(network.subnet_of(doc) or network == doc for doc in DOCUMENTATION_ADDRESSES)
    if "." not in host:
        return True
    for domain in DOCUMENTATION_DOMAINS:
        if host == domain or host.endswith("." + domain):
            return True
    try:
        address = ipaddress.ip_address(host)
    except ValueError:
        return False
    if address.is_loopback or address.is_unspecified:
        return True
    return any(address in network for network in DOCUMENTATION_ADDRESSES)


def refused_tokens(text: str, prose: bool = False) -> list[str]:
    return [token for token in connection_targets(text, prose) if not allowed(host_of(token))]


def key_file(path: pathlib.Path) -> bool:
    name = path.name.lower()
    return name.endswith(KEY_SUFFIXES) or bool(KEY_NAMES.match(name))


def scoped_files() -> list[pathlib.Path]:
    files: list[pathlib.Path] = []
    for directory in SCOPE_DIRS:
        if directory.is_dir():
            files.extend(p for p in directory.rglob("*") if p.is_file())
    for path in SCOPE_FILES:
        if path.is_file():
            files.append(path)
    for pattern in SCOPE_GLOBS:
        files.extend(p for p in ROOT.rglob(pattern) if p.is_file())
    return sorted({p for p in files if not key_file(p)})


def check_files(files: list[pathlib.Path]) -> list[str]:
    problems: list[str] = []
    for path in files:
        try:
            text = path.read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        if KEY_HEADER.search(text):
            problems.append(f"{path}: holds a private key")
            continue
        prose = path.suffix in (".md", ".mdx")
        for token in refused_tokens(text, prose):
            problems.append(f"{path}: {token} is not a placeholder or an allowed third-party host")
    return problems


def tracked_key_files() -> list[str]:
    try:
        listing = subprocess.run(
            ["git", "ls-files"], capture_output=True, text=True, check=True
        ).stdout
    except (OSError, subprocess.CalledProcessError):
        return []
    return [name for name in listing.splitlines() if key_file(pathlib.Path(name))]


def selftest() -> int:
    accepted = [
        ("a loopback url", "http://127.0.0.1:8080/healthz"),
        ("a localhost url", "https://localhost:8443/"),
        ("a documentation host", "https://app.example.test/v1/auth/callback"),
        ("a documentation ssh target", "ssh deploy@host.example.org"),
        ("an rfc 5737 address", "curl http://198.51.100.7:8080/readyz"),
        ("an allowed registry", "image: ghcr.io/owner/tributary@sha256:abc"),
        ("an allowed provider", "https://api.deepinfra.com/v1/openai"),
        ("a placeholder in angle brackets", "issuer: https://<auth-host>/"),
        ("a compose service name", "http://api:8080"),
        ("the host gateway name", "postgres://user:pw@host.docker.internal:5432/db"),
        ("a private cidr range", "trusted_proxy_cidrs=172.16.0.0/12"),
        ("a password placeholder", "postgres://user:<password>@127.0.0.1:5432/db"),
    ]
    rejected = [
        ("a public hostname", "https://tributary.example-operator.dev/"),
        ("a public ipv4", "postgres://user:pw@203.0.114.9:5432/db"),
        ("a bare ssh target", "ssh deploy@bastion.internal-host.net"),
        ("a tunnel host", "ssh -R 9000:localhost:5432 ops@10.9.8.7"),
        ("a connection string host", "dsn: postgres://zeroauthy@db.example-operator.net/zeroauthy"),
    ]
    failed = 0
    for label, text in accepted:
        if refused_tokens(text):
            print(f"check-deploy-hosts: selftest accepted case refused: {label}", file=sys.stderr)
            failed += 1
    for label, text in rejected:
        if not refused_tokens(text):
            print(f"check-deploy-hosts: selftest rejected case accepted: {label}", file=sys.stderr)
            failed += 1
    if not key_file(pathlib.Path("deploy/ca.pem")):
        print("check-deploy-hosts: selftest key-file case failed", file=sys.stderr)
        failed += 1
    if not key_file(pathlib.Path("secrets/server-key.pem")):
        print("check-deploy-hosts: selftest key-file suffix case failed", file=sys.stderr)
        failed += 1
    if refused_tokens("see [the docs](https://www.paradedb.com/docs/operate)", prose=True):
        print("check-deploy-hosts: selftest refused a prose link", file=sys.stderr)
        failed += 1
    if not refused_tokens("https://tributary.example-operator.dev/", prose=True):
        print("check-deploy-hosts: selftest accepted a public host in prose", file=sys.stderr)
        failed += 1
    if not KEY_HEADER.search("-----BEGIN OPENSSH PRIVATE KEY-----"):
        print("check-deploy-hosts: selftest key-header case failed", file=sys.stderr)
        failed += 1
    if failed:
        print(f"check-deploy-hosts: selftest failed on {failed} case(s)", file=sys.stderr)
        return 1
    print(f"check-deploy-hosts: selftest clean ({len(accepted) + len(rejected) + 5} cases)")
    return 0


def main(argv: list[str]) -> int:
    if argv and argv[0] == "--selftest":
        return selftest()
    files = scoped_files()
    problems = check_files(files)
    problems.extend(f"{name}: a tracked file may not be a private key" for name in tracked_key_files())
    if problems:
        for problem in problems:
            print(f"check-deploy-hosts: {problem}", file=sys.stderr)
        return 1
    if not files:
        print("check-deploy-hosts: no deployment files yet; skipping")
        return 0
    print(f"check-deploy-hosts: clean ({len(files)} file(s))")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
