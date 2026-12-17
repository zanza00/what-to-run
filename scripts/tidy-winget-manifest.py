#!/usr/bin/env python3
"""Rewrite the GoReleaser WinGet installer manifest into the published shape.

GoReleaser repeats `NestedInstallerType` in every installer entry and adds
`UpgradeBehavior: uninstallPrevious` to each one, while the manifests already
published in microsoft/winget-pkgs set `NestedInstallerType` once at the
manifest root and carry no `UpgradeBehavior`. The winget metadata consistency
check flags the difference, so the release pipeline runs this script on the
fork branch after GoReleaser opens the pull request.
"""

import argparse
from pathlib import Path
import sys


def tidy(text):
    """Return the manifest in the published shape, or None when it fits.

    A line reader is enough for these manifests and keeps the script free of
    a YAML dependency: it only moves and drops whole lines, so any property
    it does not know about passes through untouched.
    """
    lines = text.splitlines(keepends=True)
    end_of_line = "\n" if text.endswith(("\n", "\r\n")) else ""

    in_installers = False
    installer_type_at = None
    root_nested = False
    nested_at = []
    nested_values = set()
    drop = set()
    for index, line in enumerate(lines):
        stripped = line.strip()
        if not stripped or stripped.startswith("#"):
            continue
        indented = line[:1].isspace()
        key, separator, value = stripped.partition(":")
        if not separator:
            continue
        key = key.strip()
        if not indented and key == "Installers":
            in_installers = True
        elif not indented:
            in_installers = False
            if key == "InstallerType" and installer_type_at is None:
                installer_type_at = index
            elif key == "NestedInstallerType":
                root_nested = True
                nested_values.add(value.strip())
        elif in_installers:
            if key == "UpgradeBehavior":
                drop.add(index)
            elif key == "NestedInstallerType":
                nested_at.append(index)
                nested_values.add(value.strip())

    if not nested_values:
        raise ValueError("manifest sets no NestedInstallerType")
    if len(nested_values) > 1:
        raise ValueError(
            "installer entries disagree on NestedInstallerType: "
            f"{sorted(nested_values)}")
    if installer_type_at is None:
        raise ValueError("manifest has no root InstallerType")

    drop.update(nested_at)
    # Every dropped line sits below `Installers:`, so the root insert keeps
    # its index in the filtered list.
    nested = next(iter(nested_values))
    kept = [line for index, line in enumerate(lines) if index not in drop]
    if not root_nested:
        kept.insert(installer_type_at + 1,
                    f"NestedInstallerType: {nested}" + end_of_line)
    if kept == lines:
        return None
    return "".join(kept)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("manifest", type=Path,
                        help="zanza00.WhatToRun.installer.yaml to rewrite")
    args = parser.parse_args()
    try:
        text = args.manifest.read_text()
        result = tidy(text)
    except (OSError, ValueError) as error:
        print(error, file=sys.stderr)
        return 1
    if result is None:
        print(f"{args.manifest} already matches the published shape")
        return 0
    args.manifest.write_text(result)
    print(f"rewrote {args.manifest} into the published shape")
    return 0


if __name__ == "__main__":
    sys.exit(main())
