#!/usr/bin/python3
"""Apply the DPU static nmstate override in the live environment.

The DPUFlavorTemplate carries one or more configFiles under /etc/nmstate/.
DPF renders the per-DPU flavor into /etc/dpf/dpuflavor.yaml. This script
writes those files and runs `nmstatectl service` before the install, leaving
the default DHCP NM connections in place when no static file is present.
"""

import os
import subprocess
import sys

import yaml

FLAVOR = os.environ.get("DPU_FLAVOR_PATH", "/etc/dpf/dpuflavor.yaml")
NMSTATE_DIR = os.environ.get("NMSTATE_DIR", "/etc/nmstate")
NMSTATECTL = os.environ.get("NMSTATECTL", "/usr/bin/nmstatectl")
KEYFILE_DIR = os.environ.get("NM_KEYFILE_DIR", "/etc/NetworkManager/system-connections")

PREFIX = NMSTATE_DIR.rstrip("/") + "/"


def main() -> int:
    try:
        with open(FLAVOR, encoding="utf-8") as f:
            flavor = yaml.safe_load(f) or {}
    except FileNotFoundError:
        print(f"no flavor at {FLAVOR}; keeping DHCP")
        return 0

    config_files = (flavor.get("spec") or {}).get("configFiles") or []
    static = [
        cf for cf in config_files
        if cf.get("path", "").startswith(PREFIX)
        and cf.get("type", "cloud-init") == "cloud-init"
    ]
    if not static:
        print("no static nmstate override; keeping DHCP")
        return 0

    os.makedirs(NMSTATE_DIR, exist_ok=True)
    for cf in static:
        path = cf["path"]
        if cf.get("raw") is None:
            print(f"config file {path} has no raw content", file=sys.stderr)
            return 1
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8") as f:
            f.write(cf["raw"])
        print(f"wrote {path}")

    result = subprocess.run([NMSTATECTL, "service"], text=True,
                            capture_output=True)
    if result.stdout.strip():
        print(result.stdout.strip())
    if result.stderr.strip():
        print(result.stderr.strip(), file=sys.stderr)
    if result.returncode != 0:
        print(f"{NMSTATECTL} service failed with {result.returncode}", file=sys.stderr)
        return result.returncode

    keyfiles = [
        name for name in os.listdir(KEYFILE_DIR)
        if name.startswith("br-comm-ch") and name.endswith(".nmconnection")
    ] if os.path.isdir(KEYFILE_DIR) else []
    print(f"br-comm-ch keyfiles: {keyfiles}")
    if len(keyfiles) > 1:
        print("multiple br-comm-ch connection profiles; refusing to continue",
              file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
