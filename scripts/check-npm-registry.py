#!/usr/bin/env python3
"""Verify that a release answers on the npm registry and runs.

The registry is eventually consistent. A version can answer 404 for minutes
after the publish, and the packages of one release do not become visible
together. The script polls every package with `npm view` until all of them
answer, and then runs the launcher once through npx.

The script never polls npx itself. A failed npx caches an incomplete
dependency tree, and the next npx would read that cache instead of the
registry. Every command reads a fresh cache directory, so each one asks the
registry again.

The package list comes from scripts/publish-npm.py, which owns the npm
channel. The script imports it the way scripts/smoke-npm.py does.
"""

import argparse
import importlib.util
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time

publisher_spec = importlib.util.spec_from_file_location(
    "publisher", Path(__file__).with_name("publish-npm.py")
)
publisher = importlib.util.module_from_spec(publisher_spec)
publisher_spec.loader.exec_module(publisher)

# The packages of the v0.10.0 and v0.10.1 releases needed minutes to answer
# on the registry. The budget covers that. The job timeouts in the workflows
# cover the budget.
POLL_SECONDS = 480
POLL_INTERVAL_SECONDS = 15


def resolve(tool):
    """Return the path of a tool, or fail naming it.

    shutil.which resolves the .cmd shims on Windows, which subprocess
    cannot find on its own.
    """
    path = shutil.which(tool)
    if path is None:
        raise SystemExit(f"The verification needs {tool} on the PATH.")
    return path


def use_fresh_cache(directory):
    """Point npm at a cache directory no earlier command has written.

    npm answers from its cache when it can. A cached 404 or a cached
    incomplete install would hide the registry state the script polls.
    """
    os.environ["npm_config_cache"] = str(directory)


def is_published(npm, name, version):
    """True when the registry serves that exact version of the package.

    The check matches publisher.published. This script resolves the
    executable first: on Windows npm is a .cmd shim, which subprocess
    cannot find on its own.
    """
    result = subprocess.run(
        [npm, "view", f"{name}@{version}", "version"],
        capture_output=True, text=True,
    )
    return result.returncode == 0 and result.stdout.strip() == version


def wait_for_registry(packages, version, npm, cache_root, seconds,
                      clock=time.monotonic, sleep=time.sleep):
    """Poll every package until the registry serves them all.

    Each round reads a fresh cache directory, so every npm view asks the
    registry again instead of answering from a cached packument.
    """
    deadline = clock() + seconds
    attempt = 0
    while True:
        attempt += 1
        use_fresh_cache(cache_root / f"round-{attempt}")
        missing = [
            name for name in packages if not is_published(npm, name, version)
        ]
        if not missing:
            return
        remaining = deadline - clock()
        if remaining <= 0:
            raise SystemExit(
                f"Still missing on the registry after {seconds} seconds: "
                + ", ".join(missing)
            )
        print(f"Waiting for the registry: {', '.join(missing)}", flush=True)
        sleep(min(POLL_INTERVAL_SECONDS, remaining))


def run_launcher(npx, version, cache):
    """Run the published launcher once and return the finished process."""
    use_fresh_cache(cache)
    return subprocess.run(
        [npx, "--yes", f"{publisher.NAME}@{version}", "--version"],
        capture_output=True, text=True,
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", required=True)
    args = parser.parse_args()
    version = publisher.version_of(args.tag)
    packages = publisher.render(args.tag)
    npm = resolve("npm")
    npx = resolve("npx")
    with tempfile.TemporaryDirectory(prefix="wtr-npm-verify.") as directory:
        cache_root = Path(directory)
        wait_for_registry(packages, version, npm, cache_root, POLL_SECONDS)
        print(
            f"All {len(packages)} packages of {args.tag} answer on the registry.",
            flush=True,
        )
        result = run_launcher(npx, version, cache_root / "npx")
    output = result.stdout.strip()
    if result.returncode != 0 or output != f"wtr {version}":
        raise SystemExit(
            f"npx {publisher.NAME}@{version} --version did not print "
            f"'wtr {version}':\n{result.stdout}{result.stderr}"
        )
    print(output)


if __name__ == "__main__":
    main()
