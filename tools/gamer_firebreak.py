#!/usr/bin/env python3
"""EchoSnap's optional, pinned Gamer Firebreak checkout helper.

This tool never runs Firebreak, changes firmware, or installs on an Echo.
"""
import argparse
from pathlib import Path
import subprocess
import sys

UPSTREAM = "https://github.com/Gamer92000/gamer-firebreak"
REVISION = "6220f0b3941edd67133577266308d18a49967174"
MODELS = {
    "L4S3RE": ("laser", "community-rooted; EchoSnap unverified"),
    "B7W64E": ("brownie", "experimental rooting; EchoSnap unverified"),
    "RS03QR": ("biscuit", "Overdub supported; EchoSnap unverified"),
    "D9N29T": ("donut", "Overdub supported; EchoSnap unverified"),
    "O2T2V3": ("octave", "no verified unlock; do not flash"),
    "C78MP8": ("crumpet", "no verified unlock; do not flash"),
}

def git(*args, cwd=None):
    return subprocess.run(["git", *args], cwd=cwd, check=True,
                          text=True, stdout=subprocess.PIPE).stdout.strip()

def verify(path):
    if git("rev-parse", "HEAD", cwd=path) != REVISION:
        raise ValueError("Checkout is not at the pinned revision.")
    if git("remote", "get-url", "origin", cwd=path) not in (
        UPSTREAM, UPSTREAM + ".git"
    ):
        raise ValueError("Checkout origin is not Gamer Firebreak.")
    if git("status", "--porcelain", cwd=path):
        raise ValueError("Checkout has modifications; refusing verification.")

def prepare(path):
    if path.exists():
        verify(path)
    else:
        git("clone", "--no-checkout", UPSTREAM + ".git", str(path))
        git("checkout", "--detach", REVISION, cwd=path)
        verify(path)
    print(f"Verified pinned source: {path}")
    print("No dependencies installed, no firmware operation performed.")
    print("Review the upstream device guide before proceeding.")

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--model", help="Retail model printed on the device")
    group = p.add_mutually_exclusive_group()
    group.add_argument("--prepare", type=Path, help="Clone and verify pinned source into a new directory")
    group.add_argument("--verify", type=Path, help="Check existing source checkout without modifying it")
    a = p.parse_args()
    if a.model:
        code = a.model.strip().upper()
        found = MODELS.get(code)
        if found is None:
            print(f"{code}: unknown; do not flash.", file=sys.stderr)
            return 2
        print(f"{code}: {found[0]} — {found[1]}")
    if not a.prepare and not a.verify:
        if not a.model:
            print(f"Gamer Firebreak: {UPSTREAM}\nPinned revision: {REVISION}")
            print("Optional experimental dependency; no device changes.")
        return 0
    if a.model and code not in ("L4S3RE", "B7W64E"):
        print("The optional Gamer Firebreak route is only tracked here for Echo 4 and Dot 4.", file=sys.stderr)
        return 2
    try:
        if a.prepare:
            prepare(a.prepare.resolve())
        else:
            verify(a.verify.resolve())
            print("Pinned checkout verified.")
    except (OSError, ValueError, subprocess.CalledProcessError) as e:
        print(f"Preflight failed: {e}", file=sys.stderr)
        return 1
    return 0

if __name__ == "__main__":
    sys.exit(main())
