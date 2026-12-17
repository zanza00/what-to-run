#!/usr/bin/env python3
"""Tidy a GoReleaser WinGet installer manifest into the published shape.

GoReleaser repeats `NestedInstallerType` in every installer entry. It also
adds `UpgradeBehavior: uninstallPrevious` to each entry. The manifests
published in microsoft/winget-pkgs set `NestedInstallerType` once at the
manifest root. They carry no `UpgradeBehavior`. The winget metadata
consistency check flags the difference.

This script moves `NestedInstallerType` to the manifest root and drops every
`UpgradeBehavior` line. It moves and drops whole lines only, so any property
it does not know passes through untouched. A line reader is enough for these
manifests and keeps the script free of a YAML dependency.

The script changes nothing when the manifest has nothing to tidy. It refuses
only when a tidy would make it guess, for example when the installer entries
disagree on `NestedInstallerType` and the manifest has no root value. The
release pipeline runs it on the fork branch after GoReleaser opens the pull
request.
"""

import argparse
from pathlib import Path
import sys


def tidy(text):
    """Return the manifest in the published shape, or None when it fits.

    The returned text keeps the line endings of the input.
    """
    lines = text.splitlines(keepends=True)
    end_of_line = "\r\n" if "\r\n" in text else "\n"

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
            elif key == "UpgradeBehavior":
                drop.add(index)
        elif in_installers:
            if key == "UpgradeBehavior":
                drop.add(index)
            elif key == "NestedInstallerType":
                nested_at.append(index)
                nested_values.add(value.strip())

    drop.update(nested_at)
    if not drop:
        return None

    kept = [line for index, line in enumerate(lines) if index not in drop]
    if nested_at and not root_nested:
        if not nested_values:
            raise ValueError("manifest sets no NestedInstallerType")
        if len(nested_values) > 1:
            raise ValueError(
                "installer entries disagree on NestedInstallerType: "
                f"{sorted(nested_values)}")
        if installer_type_at is None:
            raise ValueError("manifest has no root InstallerType")
        nested = next(iter(nested_values))
        # Count the dropped lines above the anchor, so the insert lands after
        # the root InstallerType for any key order.
        anchor = installer_type_at - sum(
            1 for index in drop if index < installer_type_at)
        if not kept[anchor].endswith(("\n", "\r")):
            kept[anchor] += end_of_line
        added = f"NestedInstallerType: {nested}"
        if anchor + 1 < len(kept) or text.endswith(("\n", "\r")):
            added += end_of_line
        kept.insert(anchor + 1, added)
    return "".join(kept)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("manifest", type=Path,
                        help="zanza00.WhatToRun.installer.yaml to tidy")
    args = parser.parse_args()
    try:
        # Disable newline translation so CRLF manifests keep their endings.
        with args.manifest.open(encoding="utf-8", newline="") as source:
            text = source.read()
        result = tidy(text)
        if result is not None:
            with args.manifest.open(
                    "w", encoding="utf-8", newline="") as target:
                target.write(result)
    except (OSError, ValueError) as error:
        print(error, file=sys.stderr)
        return 1
    if result is None:
        print(f"nothing to tidy in {args.manifest}")
        return 0
    print(f"tidied {args.manifest} into the published shape")
    return 0


if __name__ == "__main__":
    sys.exit(main())
