#!/usr/bin/env python3
"""
Backend build script for admin_server.

Automatically injects git metadata (branch, tag, commit hash) into the binary
via Go ldflags, writing them to cmd.Version (and related variables).

Usage:
    python build_server.py                    # build for current platform
    python build_server.py --output bin/app   # custom output path
    python build_server.py --os linux --arch amd64   # cross compile
"""

import argparse
import os
import subprocess
import sys
from datetime import datetime, timezone

# Project constants
MODULE = "admin_server"
SERVER_DIR = "admin_server"
DEFAULT_OUTPUT = os.path.join(SERVER_DIR, "admin-server")


def run(cmd: list[str], cwd: str | None = None) -> str:
    """Run a shell command and return stripped stdout."""
    result = subprocess.run(
        cmd,
        capture_output=True,
        text=True,
        cwd=cwd,
    )
    return result.stdout.strip()


def safe_run(cmd: list[str], cwd: str | None = None, default: str = "") -> str:
    """Run a shell command, returning default on failure."""
    try:
        return run(cmd, cwd)
    except Exception:
        return default


def get_git_info(repo_dir: str) -> dict[str, str]:
    """Collect git metadata from the repository."""
    branch = safe_run(["git", "rev-parse", "--abbrev-ref", "HEAD"], cwd=repo_dir, default="unknown")
    commit = safe_run(["git", "rev-parse", "--short", "HEAD"], cwd=repo_dir, default="unknown")
    # Latest tag (may fail if no tags exist)
    tag = safe_run(["git", "describe", "--tags", "--abbrev=0"], cwd=repo_dir, default="")
    # Exact tag for current commit (may fail)
    exact_tag = safe_run(["git", "describe", "--tags", "--exact-match"], cwd=repo_dir, default="")

    return {
        "branch": branch,
        "commit": commit,
        "tag": tag,
        "exact_tag": exact_tag,
    }


def build_ldflags(version: str, build_time: str, git_branch: str, git_commit: str) -> str:
    """Construct -ldflags string for go build."""
    pkg = f"{MODULE}/cmd"
    flags = [
        f"-X {pkg}.Version={version}",
        f"-X {pkg}.BuildTime={build_time}",
        f"-X {pkg}.GitBranch={git_branch}",
        f"-X {pkg}.GitCommit={git_commit}",
        "-s", "-w",  # strip debug info to reduce binary size
    ]
    return " ".join(flags)


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Build admin_server with git-injected version info.",
    )
    parser.add_argument(
        "--output", "-o",
        default=DEFAULT_OUTPUT,
        help=f"Output binary path (default: {DEFAULT_OUTPUT})",
    )
    parser.add_argument(
        "--os",
        default="windows",
        help="Target GOOS (e.g. linux, windows, darwin)",
    )
    parser.add_argument(
        "--arch",
        default="amd64",
        help="Target GOARCH (e.g. amd64, arm64)",
    )
    parser.add_argument(
        "--version", "-v",
        default="",
        help="Override version string (default: auto-generated from git)",
    )
    parser.add_argument(
        "--extra-ldflags",
        default="",
        help="Extra ldflags to append (e.g. '-extldflags \"-static\"')",
    )
    args = parser.parse_args()

    repo_root = os.path.dirname(os.path.abspath(__file__))
    server_dir = os.path.join(repo_root, SERVER_DIR)

    # Collect git info
    git = get_git_info(repo_root)

    # Determine version string
    if args.version:
        version = args.version
    elif git["exact_tag"]:
        version = git["exact_tag"]
    elif git["tag"]:
        version = f"{git['tag']}-{git['commit']}"
    else:
        version = f"{git['branch']}-{git['commit']}"

    build_time = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")

    print(f"[build] branch:   {git['branch']}")
    print(f"[build] commit:   {git['commit']}")
    print(f"[build] tag:      {git['tag'] or '(none)'}")
    print(f"[build] version:  {version}")
    print(f"[build] time:     {build_time}")

    # Prepare environment
    env = os.environ.copy()
    if args.os:
        env["GOOS"] = args.os
    if args.arch:
        env["GOARCH"] = args.arch

    # Build ldflags
    ldflags = build_ldflags(version, build_time, git["branch"], git["commit"])
    if args.extra_ldflags:
        ldflags += f" {args.extra_ldflags}"

    # Build command
    output_path = args.output
    if args.os == "windows" and not output_path.endswith(".exe"):
        output_path += ".exe"

    build_cmd = [
        "go", "build",
        "-ldflags", ldflags,
        "-o", output_path,
        ".",
    ]

    print(f"[build] running: {' '.join(build_cmd)}")
    result = subprocess.run(build_cmd, cwd=server_dir, env=env)

    if result.returncode != 0:
        print("[build] FAILED", file=sys.stderr)
        return result.returncode

    print(f"[build] success -> {output_path}")

    # Print version for verification
    verify_cmd = [output_path, "version"]
    print(f"[build] verifying: {' '.join(verify_cmd)}")
    subprocess.run(verify_cmd)

    return 0


if __name__ == "__main__":
    sys.exit(main())
