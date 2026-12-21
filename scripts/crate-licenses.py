"""Prints the licenses of the crates that a Rust program contains.

Usage: crate-licenses.py <source directory> <target>
"""

import json
import pathlib
import subprocess
import sys

source, target = sys.argv[1:]
metadata = json.loads(
    subprocess.check_output(
        ["cargo", "metadata", "--format-version=1", "--locked",
         f"--filter-platform={target}", f"--manifest-path={source}/Cargo.toml"]
    )
)
packages = {p["id"]: p for p in metadata["packages"]}
nodes = {n["id"]: n for n in metadata["resolve"]["nodes"]}

# Follow normal dependencies only: build and test crates are not in the binary.
root = metadata["resolve"]["root"]
seen, queue = {root}, [root]
while queue:
    for dep in nodes[queue.pop()]["deps"]:
        if dep["pkg"] not in seen and any(k["kind"] is None for k in dep["dep_kinds"]):
            seen.add(dep["pkg"])
            queue.append(dep["pkg"])

for package in sorted((packages[i] for i in seen - {root}), key=lambda p: p["name"]):
    print(f"\n===== {package['name']} {package['version']} (in eza) =====")
    print(f"License: {package['license']}\n{package['repository'] or ''}")
    directory = pathlib.Path(package["manifest_path"]).parent
    for file in sorted(directory.iterdir()):
        if file.is_file() and file.name.upper().startswith(("LICENSE", "LICENCE", "COPYING", "NOTICE", "UNLICENSE")):
            print("\n" + file.read_text(errors="replace"))

print("\n===== Rust standard library (in fd, rg, bat and eza) =====")
print("License: MIT OR Apache-2.0\nhttps://github.com/rust-lang/rust")
