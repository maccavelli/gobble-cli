#!/usr/bin/env python3
"""Unit tests of scripts/check_installers.py: its parsing and its case table.

docs/decisions/0094-PLAN-one-line-install-scripts.md (P2 step 4). These need
no staged release: they read fixture values blocks shaped as go-selfupdate-lib
renders them, and check that every case the PLAN names is in the table and
that every plant names a case of its installer. Each failure prints a FAIL line
naming its test, and the run goes on.

Usage: scripts/test_check_installers.py   (exit 1 on any FAIL)
"""

from __future__ import annotations

import os
import sys
from typing import Callable

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check_installers as ci  # noqa: E402

SH_VALUES = """#!/bin/sh
# >>> selfupdate-release values
REPOSITORY='maccavelli/gobble-cli'
TAG='v1.2.3'
CHANNELS=''
INSTALLER_NAME='gobble'
ENV_PREFIX='GOBBLE'
PRODUCTS='gobble'
ASSETS='gobble darwin arm64 gobble-darwin-arm64.tar.gz tar.gz
gobble linux amd64 gobble-linux-amd64.tar.gz tar.gz
gobble linux arm64 gobble-linux-arm64.tar.gz tar.gz'
IDENTITY='gobble version --identity'
HOOKS=''
# <<< selfupdate-release values
main "$@"
"""

PS1_VALUES = """& {
    $main = {
        # >>> selfupdate-release values
        $Repository = 'maccavelli/gobble-cli'
        $Tag = 'v1.2.3'
        $Channels = @()
        $InstallerName = 'gobble'
        $EnvPrefix = 'GOBBLE'
        $Products = @('gobble')
        $Assets = @(
            @{ Product = 'gobble'; Arch = 'amd64'; Name = 'gobble-windows-amd64.zip'; Format = 'zip' }
            @{ Product = 'gobble'; Arch = 'arm64'; Name = 'gobble-windows-arm64.zip'; Format = 'zip' }
        )
        $Identity = @{ 'gobble' = @('version', '--identity') }
        # <<< selfupdate-release values
    }
} @args
"""

HASH = "0" * 64

# The cases 0094-PLAN P2 step 2 names, by installer.
PLAN_SH = {"staged-set", "ascii", "fresh", "reinstall", "pinned", "uninstall", "checksum-mismatch",
           "identity", "no-downloader", "unsupported-platform"}
PLAN_PS1 = {"staged-set", "ascii", "fresh", "reinstall", "pinned", "uninstall", "checksum-mismatch",
            "identity", "iex", "scriptblock-pinned"}


def raises(fn: Callable[[], object]) -> bool:
    try:
        fn()
    except ValueError:
        return True
    return False


def t_sh_values() -> str | None:
    v = ci.parse_sh_values(SH_VALUES)
    want = ("maccavelli/gobble-cli", "v1.2.3", "gobble", "GOBBLE", ("gobble",))
    if (v.repository, v.tag, v.name, v.env_prefix, v.products) != want:
        return f"values {v}"
    if v.assets != {("darwin", "arm64"): ("gobble-darwin-arm64.tar.gz", "tar.gz"),
                    ("linux", "amd64"): ("gobble-linux-amd64.tar.gz", "tar.gz"),
                    ("linux", "arm64"): ("gobble-linux-arm64.tar.gz", "tar.gz")}:
        return f"assets {v.assets}"
    return None


def t_ps1_values() -> str | None:
    v = ci.parse_ps1_values(PS1_VALUES)
    want = ("maccavelli/gobble-cli", "v1.2.3", "gobble", "GOBBLE", ("gobble",))
    if (v.repository, v.tag, v.name, v.env_prefix, v.products) != want:
        return f"values {v}"
    if v.assets != {("windows", "amd64"): ("gobble-windows-amd64.zip", "zip"),
                    ("windows", "arm64"): ("gobble-windows-arm64.zip", "zip")}:
        return f"assets {v.assets}"
    return None


def t_values_refused() -> str | None:
    if not raises(lambda: ci.parse_sh_values(SH_VALUES.replace("TAG='v1.2.3'\n", ""))):
        return "an install.sh with no TAG parsed"
    if not raises(lambda: ci.parse_sh_values(SH_VALUES + "TAG='v9.9.9'\n")):
        return "an install.sh with two TAG lines parsed"
    if not raises(lambda: ci.parse_ps1_values(PS1_VALUES.replace("'gobble-windows-", "'other-windows-")
                                              .replace("Product = 'gobble'", "Product = 'other'"))):
        return "an install.ps1 with no asset for its product parsed"
    return None


def t_sums() -> str | None:
    got = ci.parse_sums(f"{HASH}  a.tar.gz\n{'1' * 64}  b.zip\n".encode())
    if got != {"a.tar.gz": HASH, "b.zip": "1" * 64}:
        return f"parsed {got}"
    for bad in (f"{HASH}  a\r\n", f"{HASH[:-1]}  a\n", f"{HASH.upper()[:-1]}A  a\n", f"{HASH} a\n",
                f"{HASH}  a\n{HASH}  a\n"):
        if not raises(lambda bad=bad: ci.parse_sums(bad.encode())):
            return f"accepted {bad!r}"
    return None


def t_edit_once() -> str | None:
    if ci.edit_once("a b c", "b", "x") != "a x c":
        return "a single anchor was not replaced"
    if not raises(lambda: ci.edit_once("a b b", "b", "x")):
        return "a doubled anchor was replaced"
    if not raises(lambda: ci.edit_once("a c", "b", "x")):
        return "a missing anchor did not fail"
    return None


def t_retag_and_other_tag() -> str | None:
    if ci.other_tag("v1.2.3") == "v1.2.3" or ci.other_tag("v0.0.0") == "v0.0.0":
        return "other_tag returned its input"
    sh = ci.parse_sh_values(ci.retag(ci.SH, SH_VALUES, "v1.2.3", "v0.0.0"))
    ps = ci.parse_ps1_values(ci.retag(ci.PS1, PS1_VALUES, "v1.2.3", "v0.0.0"))
    if (sh.tag, ps.tag) != ("v0.0.0", "v0.0.0"):
        return f"retagged to {sh.tag}, {ps.tag}"
    return None


def t_case_table() -> str | None:
    if set(ci.CASES[ci.SH]) != PLAN_SH:
        return f"install.sh cases {sorted(ci.CASES[ci.SH])}, the PLAN names {sorted(PLAN_SH)}"
    if set(ci.CASES[ci.PS1]) != PLAN_PS1:
        return f"install.ps1 cases {sorted(ci.CASES[ci.PS1])}, the PLAN names {sorted(PLAN_PS1)}"
    return None


def t_plant_table() -> str | None:
    for installer, plants in ci.PLANTS.items():
        names = [p.name for p in plants]
        if len(names) != len(set(names)):
            return f"{installer}: a plant name repeats: {names}"
        for p in plants:
            if p.case not in ci.CASES[installer]:
                return f"{installer}: plant {p.name} targets {p.case}, not a case of it"
    # Every case that can be broken by an installer or SHA256SUMS change has
    # a plant (the PLAN's table).
    for installer in (ci.SH, ci.PS1):
        covered = {p.case for p in ci.PLANTS[installer]}
        missing = set(ci.CASES[installer]) - covered - {"reinstall", "scriptblock-pinned"}
        if missing:
            return f"{installer}: no plant for {sorted(missing)}"
    return None


def t_advice_dir() -> str | None:
    sh = "installed /x/gobble (v1)\nadd /x to your PATH, for example: export PATH=\"/x:$PATH\"\n"
    ps = "installed C:\\x\\gobble.exe (v1)\nadd C:\\x to your PATH to run the programs by name\n"
    if ci.advice_dir(sh, ci.SH) != "/x" or ci.advice_dir(ps, ci.PS1) != "C:\\x":
        return f"read {ci.advice_dir(sh, ci.SH)!r}, {ci.advice_dir(ps, ci.PS1)!r}"
    if ci.advice_dir("installed /x/gobble (v1)\n", ci.SH) is not None:
        return "found advice in output with none"
    return None


TESTS = [t_sh_values, t_ps1_values, t_values_refused, t_sums, t_edit_once, t_retag_and_other_tag,
         t_case_table, t_plant_table, t_advice_dir]


def main() -> int:
    bad = 0
    for t in TESTS:
        try:
            why = t()
        except Exception as e:  # noqa: BLE001 - a test's error is its FAIL line
            why = f"{type(e).__name__}: {e}"
        name = t.__name__.removeprefix("t_")
        if why is None:
            print(f"ok {name}")
        else:
            bad += 1
            print(f"FAIL {name}: {why}")
    print("test_check_installers: " + ("FAILED" if bad else "ok"))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
