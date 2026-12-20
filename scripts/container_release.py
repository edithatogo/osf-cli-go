#!/usr/bin/env python3
"""Validate a container release identity before any registry write."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re

IMAGE = "ghcr.io/edithatogo/osf-cli-go-osf-mcp"


def validate_descriptor(descriptor, ref, source_sha):
    version = descriptor.get("version")
    if not isinstance(version, str) or len(version) > 128 or not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?", version):
        raise ValueError("descriptor must contain a version suitable for the release tag")
    if ref != "refs/tags/v" + version:
        raise ValueError("select the v-prefixed tag matching server.json before publishing")
    if not re.fullmatch(r"[0-9a-f]{40}", source_sha):
        raise ValueError("release source must be an exact Git commit")
    if descriptor.get("name") != "io.github.edithatogo/osf-cli-go":
        raise ValueError("unexpected registry namespace")
    packages = descriptor.get("packages")
    if not isinstance(packages, list) or len(packages) != 1:
        raise ValueError("exactly one reviewed OCI package is required")
    package = packages[0]
    if package.get("registryType") != "oci" or package.get("identifier") != IMAGE + ":" + version:
        raise ValueError("descriptor OCI package must match the release version")
    if package.get("transport", {}).get("type") != "stdio":
        raise ValueError("the reviewed container exposes stdio only")
    return {"source_commit": source_sha, "ref": ref, "version": version,
            "image": IMAGE, "version_tag": IMAGE + ":" + version}


def validate_targets(version, text):
    version_tag = IMAGE + ":" + version
    tags = [line for line in text.splitlines() if line]
    if not tags or version_tag not in tags:
        raise ValueError("promotion must contain the descriptor version tag")
    if len(set(tags)) != len(tags):
        raise ValueError("duplicate promotion target")
    if any(tag not in {version_tag, IMAGE + ":latest"} for tag in tags):
        raise ValueError("promotion contains an unreviewed repository or tag")
    if "-" in version and IMAGE + ":latest" in tags:
        raise ValueError("a prerelease must not move the stable latest channel")
    return tags


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    preflight = sub.add_parser("preflight")
    preflight.add_argument("--descriptor", default="server.json")
    preflight.add_argument("--ref", required=True)
    preflight.add_argument("--source-sha", required=True)
    preflight.add_argument("--output", required=True)
    targets = sub.add_parser("targets")
    targets.add_argument("--version", required=True)
    targets.add_argument("--tags", required=True)
    targets.add_argument("--output", required=True)
    args = parser.parse_args()
    output = Path(args.output)
    output.mkdir(parents=True, exist_ok=True)
    if args.command == "preflight":
        payload = Path(args.descriptor).read_bytes()
        receipt = validate_descriptor(json.loads(payload), args.ref, args.source_sha)
        receipt["descriptor_sha256"] = hashlib.sha256(payload).hexdigest()
        (output / "preflight.json").write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")
        if "GITHUB_OUTPUT" in os.environ:
            with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as stream:
                stream.write("version=" + receipt["version"] + "\n")
                stream.write("version_tag=" + receipt["version_tag"] + "\n")
        print("Validated descriptor, selected tag and exact source before publication")
    else:
        tags = validate_targets(args.version, args.tags)
        (output / "targets.json").write_text(json.dumps(tags, indent=2) + "\n", encoding="utf-8")
        print("Validated all promotion targets before signing")


if __name__ == "__main__":
    main()
