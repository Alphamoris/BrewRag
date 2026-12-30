"""Check product naming while allowing exact legal and dependency identifiers."""
from pathlib import Path
import os
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
# Literal fragments avoid matching the audit's own implementation.
OLD_NAME = "rag" + "flow"
DEPENDENCIES = {
    "build.sh": ["infiniflow/" + OLD_NAME + "-build"],
    "internal/common/model_assets.go": ["infiniflow/" + OLD_NAME + "-build"],
    "tools/scripts/download_dev_deps.py": ["infiniflow/" + OLD_NAME + "-build"],
    "tools/scripts/build_windows_native_dlls.sh": ["infiniflow/" + OLD_NAME + "-build"],
    "tools/scripts/test_download_dev_deps.py": ["infiniflow/" + OLD_NAME + "-build"],
    "tools/scripts/fetch_deepdoc_testdata.sh": ["infiniflow/" + OLD_NAME + "-testdata"],
    "conf/llm_factories.json": [OLD_NAME + ".vip-api.tokenpony.cn"],
    "internal/agent/tool/anysearch_extract_contract_integration_test.go": ["infiniflow/" + OLD_NAME + "/"],
    "internal/agent/tool/anysearch_extract_integration_test.go": ["infiniflow/" + OLD_NAME + "/"],
    "tools/licensecheck/main.go": ["infiniflow|" + OLD_NAME],
}
EXCLUDED_DIRS = {".git", "node_modules", ".venv", "__pycache__", "dist", "dist-desktop", "target", ".cache", "coverage", "bin"}
errors = []
exceptions = []
for directory, dirs, files in os.walk(ROOT):
    dirs[:] = [name for name in dirs if name not in EXCLUDED_DIRS]
    for name in files:
        path = Path(directory) / name
        relative = path.relative_to(ROOT).as_posix()
        if OLD_NAME in relative.lower():
            errors.append(relative + ": old product name in path")
        if path.is_symlink():
            continue
        data = path.read_bytes().decode("utf-8", errors="replace")
        for number, line in enumerate(data.splitlines(), 1):
            if OLD_NAME not in line.lower():
                continue
            if relative in {"NOTICE", "sdk/python/NOTICE"} or re.search(r"copyright|SPDX-", line, re.I):
                exceptions.append(f"{relative}:{number}: attribution")
                continue
            remaining = line
            for allowed in DEPENDENCIES.get(relative, []):
                remaining = remaining.replace(allowed, "")
            if OLD_NAME in remaining.lower():
                errors.append(f"{relative}:{number}: {line[:180]}")
            else:
                exceptions.append(f"{relative}:{number}: third-party identifier")
for entry in exceptions:
    print("Retained " + entry)
for entry in errors:
    print("ERROR " + entry, file=sys.stderr)
print(f"Branding audit: {len(errors)} errors; {len(exceptions)} required exceptions")
sys.exit(bool(errors))
