"""Run the Python reference tests of every algorithms exercise. CI calls this; Go tests run separately."""

import pathlib
import subprocess
import sys

failed = []
folders = sorted(pathlib.Path(__file__).parent.glob("*/python"))
for folder in folders:
    result = subprocess.run([sys.executable, "-m", "unittest", "-q"], cwd=folder, capture_output=True, text=True)
    if result.returncode != 0:
        failed.append(folder.parent.name)
        print(result.stderr)
print(f"{len(folders) - len(failed)}/{len(folders)} Python exercises pass")
sys.exit(1 if failed or not folders else 0)
