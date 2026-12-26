#!/usr/bin/env python3
"""Install a staged gobble release with its own generated installers, offline.

docs/decisions/0094-MADR-one-line-install-scripts.md (state table S1 to S29)
and docs/decisions/0094-PLAN-one-line-install-scripts.md (P2, the harness).

go-selfupdate-lib's build workflow renders install.sh and install.ps1 into
each staged release (the MADR's L1, L2). This harness serves a staged set on
127.0.0.1 at /<owner>/<repo>/releases/download/<tag>/, points the installer
at it through SELFUPDATE_INSTALL_BASE_URL, and runs each case into its own
temporary directory with a temporary HOME (LOCALAPPDATA and APPDATA on
Windows). It never runs a gobble other than the one the installer under test
installs and checks, and never edits the real user Path: every install.ps1 run
sets SELFUPDATE_INSTALL_TEST_ENV_KEY, which the installer honours only with a
loopback origin, to a scratch key under HKCU\\Software that the harness deletes;
the real HKCU\\Environment Path is read before and after the run and must not
change.

Usage:
  scripts/check_installers.py --release-dir DIR --tag vX.Y.Z --installer sh [--shell sh|dash|bash]
  scripts/check_installers.py --release-dir DIR --tag vX.Y.Z --installer ps1 [--shell pwsh|powershell]
  ... --self-test

Each case prints "ok <case>" or "FAIL <case>: <why>" and the run goes on.
With --self-test the cases run first, then each plant (one production change
on a temporary copy of an installer or of SHA256SUMS) must turn its named case
red; a plant that stays green is a FAIL line.

Exit status: 0 every case passed and every plant was caught; 1 a case failed
or a plant was not caught; 2 the harness could not run (a missing shell, a
staged set it cannot read, a tag that is not the installers' own).
"""

from __future__ import annotations

import argparse
import hashlib
import http.server
import os
import platform
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import tempfile
import threading
import time
import uuid
import zipfile
from dataclasses import dataclass, field
from pathlib import Path
from typing import Callable

SH = "install.sh"
PS1 = "install.ps1"
SUMS = "SHA256SUMS"
SBOM = "gobble.spdx.json"
# 0094-MADR S24: the installer's name and variable prefix, decided, not read
# from the installer, so a staged set named otherwise fails.
NAME = "gobble"
ENV_PREFIX = "GOBBLE"
SH_SHELLS = ("sh", "dash", "bash")
PS_SHELLS = ("pwsh", "powershell")
RUN_TIMEOUT = 300
ALIVE = "check-installers: session alive"
TEST_KEY_PARENT = "Software\\gobble-check-installers"
PREVIOUS = b"previous gobble, which a refused install must leave in place\n"
CONFIG = b"# a user setting the uninstall must leave\n"
SUM_LINE = re.compile(rb"^([0-9a-f]{64})  (\S+)$")


class CannotRun(Exception):
    """The harness cannot run: exit 2."""


# ---------------------------------------------------------------------------
# The staged set


@dataclass(frozen=True)
class Values:
    """The values block the build workflow rendered into one installer."""

    repository: str
    tag: str
    name: str
    env_prefix: str
    products: tuple[str, ...]
    # (os, arch) -> (asset, format), for the first product.
    assets: dict[tuple[str, str], tuple[str, str]]


def _one(pattern: str, text: str, what: str) -> str:
    found = re.findall(pattern, text, re.MULTILINE)
    if len(found) != 1:
        raise ValueError(f"{what}: {len(found)} matches of {pattern!r}")
    return found[0]


def parse_sh_values(text: str) -> Values:
    """Read install.sh's values block."""
    products = tuple(_one(r"^PRODUCTS='([^']*)'$", text, "PRODUCTS").split())
    if not products:
        raise ValueError("PRODUCTS is empty")
    assets: dict[tuple[str, str], tuple[str, str]] = {}
    # [^']* spans the block's lines.
    for line in _one(r"^ASSETS='([^']*)'$", text, "ASSETS").split("\n"):
        parts = line.split()
        if len(parts) != 5:
            raise ValueError(f"ASSETS line {line!r} has {len(parts)} fields, want 5")
        if parts[0] == products[0]:
            assets[(parts[1], parts[2])] = (parts[3], parts[4])
    return Values(
        repository=_one(r"^REPOSITORY='([^']*)'$", text, "REPOSITORY"),
        tag=_one(r"^TAG='([^']*)'$", text, "TAG"),
        name=_one(r"^INSTALLER_NAME='([^']*)'$", text, "INSTALLER_NAME"),
        env_prefix=_one(r"^ENV_PREFIX='([^']*)'$", text, "ENV_PREFIX"),
        products=products,
        assets=assets,
    )


def parse_ps1_values(text: str) -> Values:
    """Read install.ps1's values block."""
    products = tuple(re.findall(r"'([^']*)'", _one(r"^\s*\$Products = @\(([^)]*)\)$", text, "$Products")))
    if not products:
        raise ValueError("$Products is empty")
    assets: dict[tuple[str, str], tuple[str, str]] = {}
    rows = re.findall(r"@\{ Product = '([^']+)'; Arch = '([^']+)'; Name = '([^']+)'; Format = '([^']+)' \}", text)
    for prod, arch, name, fmt in rows:
        if prod == products[0]:
            assets[("windows", arch)] = (name, fmt)
    if not assets:
        raise ValueError(f"$Assets lists nothing for {products[0]}")
    return Values(
        repository=_one(r"^\s*\$Repository = '([^']*)'$", text, "$Repository"),
        tag=_one(r"^\s*\$Tag = '([^']*)'$", text, "$Tag"),
        name=_one(r"^\s*\$InstallerName = '([^']*)'$", text, "$InstallerName"),
        env_prefix=_one(r"^\s*\$EnvPrefix = '([^']*)'$", text, "$EnvPrefix"),
        products=products,
        assets=assets,
    )


def parse_sums(data: bytes) -> dict[str, str]:
    """Parse SHA256SUMS strictly: each line "<64 lower hex>  NAME", no repeats."""
    sums: dict[str, str] = {}
    for i, line in enumerate(data.split(b"\n"), 1):
        if not line:
            continue
        m = SUM_LINE.match(line)
        if not m:
            raise ValueError(f"line {i} is not '<64 lower hex>  NAME': {line[:80]!r}")
        name = m.group(2).decode("ascii")
        if name in sums:
            raise ValueError(f"{name} is listed twice")
        sums[name] = m.group(1).decode("ascii")
    return sums


def other_tag(tag: str) -> str:
    """A valid release tag that is not tag, which the harness never serves."""
    return "v0.0.0" if tag != "v0.0.0" else "v0.0.1"


def edit_once(text: str, old: str, new: str) -> str:
    """Replace old, which must occur exactly once, with new."""
    n = text.count(old)
    if n != 1:
        raise ValueError(f"anchor found {n} times, want 1: {old[:60]!r}")
    return text.replace(old, new, 1)


def retag(installer: str, text: str, old: str, new: str) -> str:
    """The installer text with its own tag replaced: an installer of another release."""
    if installer == SH:
        return edit_once(text, f"TAG='{old}'\n", f"TAG='{new}'\n")
    return edit_once(text, f"$Tag = '{old}'\n", f"$Tag = '{new}'\n")


@dataclass
class Release:
    dir: Path
    tag: str
    installer: str  # SH or PS1, the one under test
    values: Values
    platform: tuple[str, str]
    archive: str  # this platform's asset
    member: str  # the program inside it


def host_platform(installer: str) -> tuple[str, str]:
    """The platform the installer under test will detect, as Go names."""
    if installer == PS1:
        arch = os.environ.get("PROCESSOR_ARCHITEW6432") or os.environ.get("PROCESSOR_ARCHITECTURE", "")
        return "windows", {"AMD64": "amd64", "ARM64": "arm64"}.get(arch.upper(), arch.lower())
    machine = platform.machine().lower()
    arch = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}.get(machine, machine)
    return sys.platform, arch


def load_release(release_dir: Path, tag: str, installer: str) -> Release:
    if not release_dir.is_dir():
        raise CannotRun(f"{release_dir} is not a directory")
    for name in (SUMS, SH, PS1):
        if not (release_dir / name).is_file():
            raise CannotRun(f"the staged set has no {name}")
    text = (release_dir / installer).read_text(encoding="utf-8", errors="replace")
    try:
        values = parse_sh_values(text) if installer == SH else parse_ps1_values(text)
    except ValueError as e:
        raise CannotRun(f"{installer}: {e}") from e
    if values.tag != tag:
        raise CannotRun(f"{installer} installs {values.tag}, not --tag {tag}")
    plat = host_platform(installer)
    if plat not in values.assets:
        raise CannotRun(f"{installer} ships no asset for {plat[0]}/{plat[1]}, this host")
    archive = values.assets[plat][0]
    member = values.products[0] + (".exe" if installer == PS1 else "")
    return Release(release_dir, tag, installer, values, plat, archive, member)


def member_bytes(path: Path, member: str) -> bytes:
    """The program inside an archive."""
    if path.name.endswith(".zip"):
        with zipfile.ZipFile(path) as z:
            return z.read(member)
    with tarfile.open(path, "r:gz") as t:
        f = t.extractfile(member)
        if f is None:
            raise ValueError(f"{path.name} holds no file {member}")
        return f.read()


# ---------------------------------------------------------------------------
# The loopback origin


class Origin:
    """Serves routes[tag][name] -> file at /<repository>/releases/download/<tag>/<name>."""

    def __init__(self, repository: str) -> None:
        self.repository = repository
        self.routes: dict[str, dict[str, Path]] = {}
        origin = self

        class Handler(http.server.BaseHTTPRequestHandler):
            def do_GET(self) -> None:  # noqa: N802 - the http.server name
                path = origin.lookup(self.path)
                if path is None:
                    self.send_error(404)
                    return
                data = path.read_bytes()
                self.send_response(200)
                self.send_header("Content-Type", "application/octet-stream")
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def log_message(self, format: str, *args: object) -> None:  # noqa: A002
                return

        self.server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.base = f"http://127.0.0.1:{self.server.server_address[1]}"
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    def lookup(self, url_path: str) -> Path | None:
        prefix = f"/{self.repository}/releases/download/"
        if not url_path.startswith(prefix):
            return None
        tag, _, name = url_path[len(prefix):].partition("/")
        return self.routes.get(tag, {}).get(name)

    def url(self, tag: str, name: str) -> str:
        return f"{self.base}/{self.repository}/releases/download/{tag}/{name}"

    def close(self) -> None:
        self.server.shutdown()
        self.server.server_close()


# ---------------------------------------------------------------------------
# Running an installer


@dataclass
class Result:
    code: int
    out: str
    err: str

    def why(self) -> str:
        tail = (self.err.strip() or self.out.strip()).splitlines()[-3:]
        return f"exit {self.code}: " + " | ".join(tail)


@dataclass
class Ctx:
    release: Release
    shell: str  # the shell's name
    shell_path: str
    origin: Origin
    root: Path
    # A plant: served files that replace the staged ones, by name.
    overlay: dict[str, Path] = field(default_factory=dict)
    key: str = ""
    _want: bytes | None = None

    # -- the staged set, with the plant's overlay

    def file(self, name: str) -> Path:
        return self.overlay.get(name, self.release.dir / name)

    def names(self) -> list[str]:
        return sorted({p.name for p in self.release.dir.iterdir() if p.is_file()} | set(self.overlay))

    def installer_text(self) -> str:
        return self.file(self.release.installer).read_text(encoding="utf-8", errors="replace")

    def want(self) -> bytes:
        if self._want is None:
            self._want = member_bytes(self.release.dir / self.release.archive, self.release.member)
        return self._want

    def serve(self, extra: dict[str, Path] | None = None) -> dict[str, Path]:
        """The staged set with the plant's overlay, then extra, by name."""
        files = {n: self.file(n) for n in self.names()}
        files.update(extra or {})
        return files

    def route(self, routes: dict[str, dict[str, Path]]) -> None:
        self.origin.routes = routes

    # -- a case's own directories

    def case_dir(self, case: str) -> Path:
        d = Path(tempfile.mkdtemp(prefix=case + "-", dir=self.root))
        for sub in ("home", "localappdata", "appdata"):
            (d / sub).mkdir()
        return d

    def env(self, d: Path, extra: dict[str, str] | None = None) -> dict[str, str]:
        # No installer variable, test hook or shell start-up file of the
        # caller's reaches the installer (bash reads BASH_ENV, sh reads ENV).
        env = {
            k: v for k, v in os.environ.items()
            if not k.upper().startswith(("GOBBLE_", "SELFUPDATE_")) and k.upper() not in ("BASH_ENV", "ENV")
        }
        home = d / "home"
        env.update(
            HOME=str(home),
            XDG_CONFIG_HOME=str(home / ".config"),
            XDG_DATA_HOME=str(home / ".local" / "share"),
            XDG_STATE_HOME=str(home / ".local" / "state"),
            XDG_CACHE_HOME=str(home / ".cache"),
            GOBBLE_HOME=str(d / "gobble-home"),
            SELFUPDATE_INSTALL_BASE_URL=self.origin.base,
        )
        if self.release.installer == PS1:
            env.update(
                LOCALAPPDATA=str(d / "localappdata"),
                APPDATA=str(d / "appdata"),
                SELFUPDATE_INSTALL_TEST_ENV_KEY=self.key,
            )
        env.update(extra or {})
        return env

    def run(self, d: Path, args: list[str], *, extra: dict[str, str] | None = None,
            command: str | None = None, path: str | None = None, installer: Path | None = None) -> Result:
        """Run the installer: as a file with args, or, for install.ps1, a -Command script."""
        env = self.env(d, extra)
        if path is not None:
            env["PATH"] = path
        script = installer or self.file(self.release.installer)
        if self.release.installer == SH:
            argv = [self.shell_path, str(script), *args]
        else:
            argv = [self.shell_path, "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass"]
            argv += ["-Command", command] if command is not None else ["-File", str(script), *args]
        try:
            p = subprocess.run(argv, env=env, cwd=d, stdin=subprocess.DEVNULL, capture_output=True,
                               timeout=RUN_TIMEOUT, check=False)
        except subprocess.TimeoutExpired:
            return Result(-1, "", f"timed out after {RUN_TIMEOUT}s")
        return Result(p.returncode, p.stdout.decode("utf-8", "replace"), p.stderr.decode("utf-8", "replace"))

    # -- what the platform calls things

    @property
    def exe(self) -> str:
        return self.release.member

    def dir_args(self, d: Path) -> list[str]:
        return ["--dir", str(d)] if self.release.installer == SH else ["-InstallDir", str(d), "-NoPathUpdate"]

    def version_args(self, tag: str) -> list[str]:
        return ["--version", tag] if self.release.installer == SH else ["-Version", tag]

    def uninstall_args(self) -> list[str]:
        return ["--uninstall"] if self.release.installer == SH else ["-Uninstall"]

    def retagged(self, d: Path, new: str) -> Path:
        """A copy of the installer under test that names another release as its own."""
        path = d / self.release.installer
        path.write_text(retag(self.release.installer, self.installer_text(), self.release.tag, new),
                        encoding="utf-8", newline="")
        return path


# ---------------------------------------------------------------------------
# Checks


def same_path(a: str, b: Path) -> bool:
    return os.path.normcase(os.path.realpath(a)) == os.path.normcase(os.path.realpath(b))


def advice_dir(out: str, installer: str) -> str | None:
    """The folder the installer's PATH advice names, or None."""
    pattern = r"^add (.+) to your PATH, for example" if installer == SH else r"^add (.+) to your PATH to run"
    m = re.search(pattern, out, re.MULTILINE)
    return m.group(1).strip() if m else None


def leftovers(d: Path) -> list[str]:
    return sorted(p.name for p in d.iterdir() if p.name.startswith(f".{NAME}-install.")) if d.is_dir() else []


def installed(ctx: Ctx, d: Path, res: Result) -> str | None:
    """None when d holds exactly the staged program, with no work folder left."""
    if res.code != 0:
        return res.why()
    exe = d / ctx.exe
    if not exe.is_file():
        return f"{exe} is missing after exit 0"
    if exe.read_bytes() != ctx.want():
        return f"{exe} is not the program in {ctx.release.archive}"
    if ctx.release.installer == SH and not os.stat(exe).st_mode & stat.S_IXUSR:
        return f"{exe} is not executable"
    if leftovers(d):
        return f"work folders left in {d}: {leftovers(d)}"
    return None


def user_path_key(ctx: Ctx) -> str | None:
    """The scratch key's Path value, or None when there is none."""
    import winreg  # noqa: PLC0415 - Windows only

    try:
        with winreg.OpenKey(winreg.HKEY_CURRENT_USER, ctx.key) as k:
            return str(winreg.QueryValueEx(k, "Path")[0])
    except FileNotFoundError:
        return None


def delete_key(name: str) -> None:
    import winreg  # noqa: PLC0415 - Windows only

    try:
        winreg.DeleteKey(winreg.HKEY_CURRENT_USER, name)
    except FileNotFoundError:
        pass
    except OSError:
        # A parent that still has sub keys stays.
        pass


def real_user_path() -> str | None:
    import winreg  # noqa: PLC0415 - Windows only

    try:
        with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment") as k:
            return str(winreg.QueryValueEx(k, "Path")[0])
    except FileNotFoundError:
        return None


# ---------------------------------------------------------------------------
# The cases. Each returns None when it passes, or why it failed.


def case_staged_set(ctx: Ctx) -> str | None:
    """S3, S21: both installers ship, beside the archives, and SHA256SUMS lists neither."""
    sums = parse_sums(ctx.file(SUMS).read_bytes())
    for name in (SH, PS1):
        if name in sums:
            return f"{SUMS} lists {name}; the installers are extras, not checksummed assets"
    archives = {a for v in (parse_sh_values(ctx.file(SH).read_text("utf-8", "replace")).assets,
                            parse_ps1_values(ctx.file(PS1).read_text("utf-8", "replace")).assets)
                for a, _ in v.values()}
    if set(sums) != archives:
        return f"{SUMS} lists {sorted(sums)}, the installers download {sorted(archives)}"
    for name, want in sums.items():
        got = hashlib.sha256(ctx.file(name).read_bytes()).hexdigest()
        if got != want:
            return f"{name} hashes to {got}, {SUMS} says {want}"
    expect = sorted(archives | {SUMS, SH, PS1, SBOM})
    if ctx.names() != expect:
        return f"the staged set is {ctx.names()}, want {expect}"
    return None


def case_ascii(ctx: Ctx) -> str | None:
    """S18: every byte of both installers is ASCII."""
    for name in (SH, PS1):
        data = ctx.file(name).read_bytes()
        high = [i for i, b in enumerate(data) if b > 127]
        if high:
            return f"{name} has {len(high)} bytes above 127, the first at offset {high[0]}"
    return None


def case_fresh(ctx: Ctx) -> str | None:
    """S6, S7, S9, S10: the default folder, PATH advice, and (Windows) no Path edit with -NoPathUpdate."""
    d = ctx.case_dir("fresh")
    ctx.route({ctx.release.tag: ctx.serve()})
    if ctx.release.installer == SH:
        target = d / "home" / ".local" / "bin"
        res = ctx.run(d, [])
    else:
        target = d / "localappdata" / "Programs" / NAME
        res = ctx.run(d, ["-NoPathUpdate"])
    if (why := installed(ctx, target, res)) is not None:
        return why
    if ctx.release.installer == PS1:
        # S10 first: the registry is the primary evidence, so a plant that edits it fails here, not on the advice.
        value = user_path_key(ctx)
        if value is not None and str(target).lower() in value.lower():
            return f"-NoPathUpdate given, but the user Path gained {target}: {value!r}"
    if (named := advice_dir(res.out, ctx.release.installer)) is None:
        return f"no PATH advice for {target}, which is not on PATH: {res.out.strip()!r}"
    if not same_path(named, target):
        return f"the PATH advice names {named}, want {target}"
    if (target / (ctx.exe + ".prev")).exists():
        return "a .prev was written by a first install"
    return None


def case_reinstall(ctx: Ctx) -> str | None:
    """S11: a second install replaces the first, which stays as .prev."""
    d = ctx.case_dir("reinstall")
    target = d / "bin"
    ctx.route({ctx.release.tag: ctx.serve()})
    if (why := installed(ctx, target, ctx.run(d, ctx.dir_args(target)))) is not None:
        return "first run: " + why
    first = (target / ctx.exe).read_bytes()
    if (why := installed(ctx, target, ctx.run(d, ctx.dir_args(target)))) is not None:
        return "second run: " + why
    prev = target / (ctx.exe + ".prev")
    if not prev.is_file() or prev.read_bytes() != first:
        return f"{prev} does not hold the first install"
    return None


def case_pinned(ctx: Ctx) -> str | None:
    """S12: an installer of another release installs the pinned tag, by option and by variable."""
    d = ctx.case_dir("pinned")
    script = ctx.retagged(d, other_tag(ctx.release.tag))
    ctx.route({ctx.release.tag: ctx.serve()})
    target = d / "bin"
    res = ctx.run(d, [*ctx.version_args(ctx.release.tag), *ctx.dir_args(target)], installer=script)
    if (why := installed(ctx, target, res)) is not None:
        return "by option: " + why
    target2 = d / "bin2"
    res = ctx.run(d, ctx.dir_args(target2), installer=script, extra={f"{ENV_PREFIX}_VERSION": ctx.release.tag})
    if (why := installed(ctx, target2, res)) is not None:
        return f"by {ENV_PREFIX}_VERSION: " + why
    return None


def case_uninstall(ctx: Ctx) -> str | None:
    """S13: --uninstall removes the program and its .prev, and leaves configuration."""
    d = ctx.case_dir("uninstall")
    target = d / "bin"
    ctx.route({ctx.release.tag: ctx.serve()})
    for n in (1, 2):
        if (why := installed(ctx, target, ctx.run(d, ctx.dir_args(target)))) is not None:
            return f"install {n}: " + why
    config = (d / "home" / ".config" / NAME if ctx.release.installer == SH else d / "appdata" / NAME) / "settings.yaml"
    config.parent.mkdir(parents=True)
    config.write_bytes(CONFIG)
    res = ctx.run(d, [*ctx.uninstall_args(), *ctx.dir_args(target)])
    if res.code != 0:
        return res.why()
    for name in (ctx.exe, ctx.exe + ".prev"):
        if (target / name).exists():
            return f"{target / name} is still there after the uninstall"
    if not config.is_file() or config.read_bytes() != CONFIG:
        return f"{config} was changed"
    return None


def case_checksum_mismatch(ctx: Ctx) -> str | None:
    """S4: an archive whose bytes differ from SHA256SUMS is refused, exit 2, nothing changed."""
    d = ctx.case_dir("checksum-mismatch")
    bad = d / ctx.release.archive
    data = bytearray(ctx.file(ctx.release.archive).read_bytes())
    data[len(data) // 2] ^= 0xFF
    bad.write_bytes(bytes(data))
    ctx.route({ctx.release.tag: ctx.serve({ctx.release.archive: bad})})
    target = d / "bin"
    target.mkdir()
    (target / ctx.exe).write_bytes(PREVIOUS)
    res = ctx.run(d, ctx.dir_args(target))
    if res.code != 2 or "does not match SHA256SUMS" not in res.err:
        return f"want exit 2 and 'does not match SHA256SUMS'; got {res.why()}"
    if (target / ctx.exe).read_bytes() != PREVIOUS:
        return "the previous program was changed"
    if (target / (ctx.exe + ".prev")).exists() or leftovers(target):
        return f"files left in {target}: {sorted(p.name for p in target.iterdir())}"
    return None


def case_identity(ctx: Ctx) -> str | None:
    """S11: a program that does not report the installer's tag is put back, exit 2."""
    d = ctx.case_dir("identity")
    wrong = other_tag(ctx.release.tag)
    script = ctx.retagged(d, wrong)
    files = ctx.serve()
    ctx.route({ctx.release.tag: files, wrong: files})
    target = d / "bin"
    target.mkdir()
    (target / ctx.exe).write_bytes(PREVIOUS)
    res = ctx.run(d, ctx.dir_args(target), installer=script)
    if res.code != 2 or "do not report" not in res.err:
        return f"want exit 2 and 'do not report'; got {res.why()}"
    if (target / ctx.exe).read_bytes() != PREVIOUS:
        return "the previous program was not restored"
    if (target / (ctx.exe + ".prev")).exists():
        return "a .prev was left after the restore"
    return None


# The tools install.sh uses before it downloads; curl and wget are left out.
NO_DOWNLOADER_TOOLS = ("awk", "cat", "chmod", "cut", "grep", "head", "id", "mkdir", "mktemp", "mv", "rm",
                       "sort", "sysctl", "tr", "uname")


def case_no_downloader(ctx: Ctx) -> str | None:
    """S17: with neither curl nor wget, exit 1 and nothing installed."""
    d = ctx.case_dir("no-downloader")
    bindir = d / "path"
    bindir.mkdir()
    for tool in NO_DOWNLOADER_TOOLS:
        found = shutil.which(tool) or shutil.which(tool, path="/usr/sbin:/sbin")
        if found:
            os.symlink(found, bindir / tool)
    ctx.route({ctx.release.tag: ctx.serve()})
    target = d / "bin"
    res = ctx.run(d, ctx.dir_args(target), path=str(bindir))
    if res.code != 1 or "curl or wget is required" not in res.err:
        return f"want exit 1 and 'curl or wget is required'; got {res.why()}"
    if (target / ctx.exe).exists() or leftovers(target):
        return f"files left in {target}"
    return None


STUB_UNAME = "#!/bin/sh\ncase $1 in -m) echo x86_64 ;; *) echo Darwin ;; esac\n"
STUB_SYSCTL = "#!/bin/sh\necho 0\n"


def case_unsupported_platform(ctx: Ctx) -> str | None:
    """S2: darwin/amd64 (a stub uname) is refused, exit 1, naming the shipped platforms."""
    d = ctx.case_dir("unsupported-platform")
    stubs = d / "stubs"
    stubs.mkdir()
    for name, body in (("uname", STUB_UNAME), ("sysctl", STUB_SYSCTL)):
        (stubs / name).write_text(body, encoding="ascii")
        (stubs / name).chmod(0o755)
    ctx.route({ctx.release.tag: ctx.serve()})
    target = d / "bin"
    res = ctx.run(d, ctx.dir_args(target), path=f"{stubs}{os.pathsep}{os.environ.get('PATH', '')}")
    if res.code != 1 or "darwin/amd64 is not a platform" not in res.err or "darwin/arm64" not in res.err:
        return f"want exit 1 naming darwin/amd64 and darwin/arm64; got {res.why()}"
    if target.exists():
        return f"{target} was created"
    return None


IEX = "$ErrorActionPreference = 'Stop'; irm $env:CHECK_INSTALLERS_URL | iex; [Console]::Out.WriteLine('" + ALIVE + "')"
SCRIPTBLOCK = ("$ErrorActionPreference = 'Stop'; & ([scriptblock]::Create((irm $env:CHECK_INSTALLERS_URL)))"
               " -Version $env:CHECK_INSTALLERS_TAG -InstallDir $env:CHECK_INSTALLERS_DIR -NoPathUpdate;"
               " [Console]::Out.WriteLine('" + ALIVE + "')")


def case_iex(ctx: Ctx) -> str | None:
    """S19, S20: irm | iex installs, with options through the variables, and the session goes on."""
    d = ctx.case_dir("iex")
    ctx.route({ctx.release.tag: ctx.serve()})
    target = d / "bin"
    res = ctx.run(d, [], command=IEX, extra={
        "CHECK_INSTALLERS_URL": ctx.origin.url(ctx.release.tag, PS1),
        f"{ENV_PREFIX}_INSTALL_DIR": str(target), f"{ENV_PREFIX}_NO_PATH_UPDATE": "1"})
    if (why := installed(ctx, target, res)) is not None:
        return why
    if ALIVE not in res.out:
        return "the caller's session ended with the installer"
    return None


def case_scriptblock_pinned(ctx: Ctx) -> str | None:
    """S19, S20: a pinned install from another release's installer, as a script block and through iex."""
    d = ctx.case_dir("scriptblock-pinned")
    script = ctx.retagged(d, other_tag(ctx.release.tag))
    ctx.route({ctx.release.tag: ctx.serve({PS1: script})})
    url = ctx.origin.url(ctx.release.tag, PS1)
    target = d / "bin"
    res = ctx.run(d, [], command=SCRIPTBLOCK, extra={
        "CHECK_INSTALLERS_URL": url, "CHECK_INSTALLERS_TAG": ctx.release.tag, "CHECK_INSTALLERS_DIR": str(target)})
    if (why := installed(ctx, target, res)) is not None:
        return "script block: " + why
    if ALIVE not in res.out:
        return "script block: the caller's session ended with the installer"
    target2 = d / "bin2"
    res = ctx.run(d, [], command=IEX, extra={
        "CHECK_INSTALLERS_URL": url, f"{ENV_PREFIX}_VERSION": ctx.release.tag,
        f"{ENV_PREFIX}_INSTALL_DIR": str(target2), f"{ENV_PREFIX}_NO_PATH_UPDATE": "1"})
    if (why := installed(ctx, target2, res)) is not None:
        return f"iex with {ENV_PREFIX}_VERSION: " + why
    if ALIVE not in res.out:
        return f"iex with {ENV_PREFIX}_VERSION: the caller's session ended with the installer"
    return None


Case = Callable[[Ctx], "str | None"]

CASES: dict[str, dict[str, Case]] = {
    SH: {
        "staged-set": case_staged_set,
        "ascii": case_ascii,
        "fresh": case_fresh,
        "reinstall": case_reinstall,
        "pinned": case_pinned,
        "uninstall": case_uninstall,
        "checksum-mismatch": case_checksum_mismatch,
        "identity": case_identity,
        "no-downloader": case_no_downloader,
        "unsupported-platform": case_unsupported_platform,
    },
    PS1: {
        "staged-set": case_staged_set,
        "ascii": case_ascii,
        "fresh": case_fresh,
        "reinstall": case_reinstall,
        "pinned": case_pinned,
        "uninstall": case_uninstall,
        "checksum-mismatch": case_checksum_mismatch,
        "identity": case_identity,
        "iex": case_iex,
        "scriptblock-pinned": case_scriptblock_pinned,
    },
}


# ---------------------------------------------------------------------------
# The plants (0094-PLAN, "Tests against the MADR's decided rows")


@dataclass(frozen=True)
class Plant:
    name: str
    row: str
    case: str
    # Builds the overlay in a temporary directory from the staged set.
    build: Callable[[Ctx, Path], dict[str, Path]]


def edit_plant(old: str, new: str) -> Callable[[Ctx, Path], dict[str, Path]]:
    def build(ctx: Ctx, d: Path) -> dict[str, Path]:
        name = ctx.release.installer
        path = d / name
        path.write_text(edit_once((ctx.release.dir / name).read_text("utf-8"), old, new), encoding="utf-8", newline="")
        return {name: path}
    return build


def append_plant(name_of: Callable[[Ctx], str], extra: Callable[[Ctx], bytes]) -> Callable[[Ctx, Path], dict[str, Path]]:
    def build(ctx: Ctx, d: Path) -> dict[str, Path]:
        name = name_of(ctx)
        path = d / name
        path.write_bytes((ctx.release.dir / name).read_bytes() + extra(ctx))
        return {name: path}
    return build


def sums_listing_installer(ctx: Ctx) -> bytes:
    digest = hashlib.sha256((ctx.release.dir / SH).read_bytes()).hexdigest()
    return f"{digest}  {SH}\n".encode("ascii")


PLANTS: dict[str, list[Plant]] = {
    SH: [
        Plant("platform-check-removed", "S2", "unsupported-platform",
              edit_plant('[ -n "$(asset_for "$prod")" ] ||', 'true ||')),
        Plant("sums-list-installer", "S3", "staged-set", append_plant(lambda c: SUMS, sums_listing_installer)),
        Plant("hash-check-passes", "S4", "checksum-mismatch",
              edit_plant('[ "$got" = "$want" ] ||', 'true ||')),
        Plant("no-path-advice", "S6, S9", "fresh",
              edit_plant('*) say "add $DIR to your PATH', '*) : "add $DIR to your PATH')),
        Plant("identity-skipped", "S11", "identity",
              edit_plant('if ! check_identity "$DIR"; then', 'if false; then')),
        Plant("version-ignored", "S12", "pinned",
              edit_plant('VERSION=$2; shift 2 ;;', 'shift 2 ;;')),
        Plant("prev-left", "S13", "uninstall",
              edit_plant('rm -f "$DIR/$prod" "$DIR/$prod.prev" || :', 'rm -f "$DIR/$prod" || :')),
        Plant("cat-fallthrough", "S17", "no-downloader",
              edit_plant('die 1 "curl or wget is required"', 'cat "$1" >"$2"')),
        Plant("non-ascii", "S18", "ascii", append_plant(lambda c: SH, lambda c: "# \u00e9\n".encode("utf-8"))),
    ],
    PS1: [
        Plant("sums-list-installer", "S3", "staged-set", append_plant(lambda c: SUMS, sums_listing_installer)),
        Plant("hash-check-passes", "S4", "checksum-mismatch",
              edit_plant("if ($got -cne $listed) {", "if ($false) {")),
        Plant("no-path-advice", "S6, S9", "fresh",
              edit_plant('Write-Line "add $dir to your PATH', '$null = "add $dir to your PATH')),
        # What the build renders from a spec with no installer name: the
        # repository's name, gobble-cli, and its prefix.
        Plant("name-unset", "S7, S24", "fresh",
              edit_plant(f"$InstallerName = '{NAME}'\n        $EnvPrefix = '{ENV_PREFIX}'\n",
                         f"$InstallerName = '{NAME}-cli'\n        $EnvPrefix = '{ENV_PREFIX}_CLI'\n")),
        Plant("no-path-update-ignored", "S10", "fresh",
              edit_plant("$skipPath = $NoPathUpdate -or ((Get-EnvSetting 'NO_PATH_UPDATE') -eq '1')",
                         "$skipPath = $false")),
        Plant("identity-skipped", "S11", "identity",
              edit_plant("if (-not (Test-Identity $dir $selected $want)) {", "if ($false) {")),
        Plant("version-ignored", "S12", "pinned", edit_plant("$want = $Version\n", "$want = ''\n")),
        Plant("prev-left", "S13", "uninstall",
              edit_plant('Remove-Item -LiteralPath $exe, "$exe.prev" -Force', "Remove-Item -LiteralPath $exe -Force")),
        Plant("non-ascii", "S18", "ascii", append_plant(lambda c: PS1, lambda c: "# \u00e9\n".encode("utf-8"))),
        Plant("exits-session", "S19, S20", "iex", append_plant(lambda c: PS1, lambda c: b"exit 0\n")),
    ],
}


# ---------------------------------------------------------------------------
# The run


def run_case(ctx: Ctx, name: str) -> str | None:
    ctx.key = f"{TEST_KEY_PARENT}\\{uuid.uuid4().hex}"
    try:
        return CASES[ctx.release.installer][name](ctx)
    except Exception as e:  # noqa: BLE001 - a case's error is its FAIL line
        return f"{type(e).__name__}: {e}"
    finally:
        if ctx.release.installer == PS1 and sys.platform == "win32":
            delete_key(ctx.key)


def remove_tree(path: Path) -> None:
    for _ in range(10):
        shutil.rmtree(path, ignore_errors=True)
        if not path.exists():
            return
        time.sleep(0.5)


def resolve_shell(installer: str, shell: str | None) -> tuple[str, str]:
    if installer == SH:
        name = shell or "sh"
        if name not in SH_SHELLS:
            raise CannotRun(f"--shell {name} is not one of {', '.join(SH_SHELLS)} for {SH}")
        if sys.platform == "win32":
            raise CannotRun(f"{SH} is for Linux and macOS")
    else:
        name = shell or "pwsh"
        if name not in PS_SHELLS:
            raise CannotRun(f"--shell {name} is not one of {', '.join(PS_SHELLS)} for {PS1}")
        if sys.platform != "win32":
            raise CannotRun(f"{PS1} is for Windows; its PowerShell checks run on a Windows host")
    path = shutil.which(name)
    if path is None:
        raise CannotRun(f"{name} is not on PATH")
    return name, path


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--release-dir", required=True, type=Path, help="the staged release set")
    ap.add_argument("--tag", required=True, help="the release tag the installers were rendered for")
    ap.add_argument("--installer", required=True, choices=("sh", "ps1"))
    ap.add_argument("--shell", help="sh, dash or bash for install.sh; pwsh or powershell for install.ps1")
    ap.add_argument("--self-test", action="store_true", help="also require every plant to turn its case red")
    args = ap.parse_args(argv)
    installer = SH if args.installer == "sh" else PS1
    try:
        shell, shell_path = resolve_shell(installer, args.shell)
        release = load_release(args.release_dir.resolve(), args.tag, installer)
    except CannotRun as e:
        print(f"check_installers: cannot run: {e}", file=sys.stderr)
        return 2

    root = Path(tempfile.mkdtemp(prefix="check-installers-"))
    origin = Origin(release.values.repository)
    ctx = Ctx(release, shell, shell_path, origin, root)
    windows = installer == PS1
    before = real_user_path() if windows else None
    failed = 0
    uncaught = 0
    print(f"check_installers: {installer} under {shell} ({shell_path}), {release.tag}, "
          f"{release.platform[0]}/{release.platform[1]} from {release.archive}")
    try:
        for name in CASES[installer]:
            why = run_case(ctx, name)
            if why is None:
                print(f"ok {name}")
            else:
                failed += 1
                print(f"FAIL {name}: {why}")
        if args.self_test:
            for plant in PLANTS[installer]:
                d = Path(tempfile.mkdtemp(prefix="plant-", dir=root))
                try:
                    ctx.overlay = plant.build(ctx, d)
                except (OSError, ValueError) as e:
                    uncaught += 1
                    print(f"FAIL plant {plant.name} ({plant.row}): cannot be planted: {e}")
                    continue
                try:
                    why = run_case(ctx, plant.case)
                finally:
                    ctx.overlay = {}
                if why is None:
                    uncaught += 1
                    print(f"FAIL plant {plant.name} ({plant.row}): {plant.case} stayed green")
                else:
                    print(f"ok plant {plant.name} ({plant.row}): {plant.case} went red: {why}")
    finally:
        origin.close()
        if windows:
            after = real_user_path()
            if after != before:
                failed += 1
                print("FAIL user-path: the real user Path changed during the run")
            else:
                print("ok user-path-untouched")
            delete_key(TEST_KEY_PARENT)
        remove_tree(root)
    plants = f", {len(PLANTS[installer])} plants, {uncaught} not caught" if args.self_test else ""
    print(f"check_installers: {len(CASES[installer])} cases, {failed} failed{plants}")
    return 1 if failed or uncaught else 0


if __name__ == "__main__":
    sys.exit(main())
