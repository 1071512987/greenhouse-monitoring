"""Export a small, offline exhibit from an existing tomato evaluation (no model)."""
import csv
import json
import re
import sys
import secrets
from pathlib import Path

from PIL import Image, ImageOps

root = Path(sys.argv[1])
out = Path(__file__).resolve().parents[1] / "frontend/public/phenotype"
out.mkdir(parents=True, exist_ok=True)
run = root / "output/test_our_greenhouse_20260426_170929"
images = root / "new_data_fruit/our_data_all/processed_crop"
log = (run / "testing.log").read_text(encoding="utf-8")
counts = json.loads((run / "total_count_results.json").read_text())
with (run / "visible_count_detail.csv").open(encoding="utf-8-sig", newline="") as stream:
    rows = list(csv.reader(stream))[1:]
assert len(rows) == len(counts["total_count_predictions"]) == 40
cases = []
dataset = json.loads((images / "annotations_our_all.json").read_text(encoding="utf-8"))
ids = {v["file_name"]: v["id"] for v in dataset["images"]}
plants = {v["image_id"]: v["attributes"] for v in dataset["annotations"] if v["category_id"] == 0}
catalog = {}
for i, row in enumerate(rows):
    filename = row[0]
    prediction, reference = int(row[6]), int(row[7])
    assert (prediction, reference) == (counts["total_count_predictions"][i], counts["total_count_ground_truth"][i])
    stem = secrets.token_hex(16)
    a = plants[ids[filename]]
    assert a["fruit_count"] == reference, (filename, a["fruit_count"], reference)
    traits = dict(height=a["plant_height"], weight=a["fresh_weight"], area=a["leaf_area"], fruit=reference)
    assert all(isinstance(x, (int,float)) and 0 <= x < float("inf") for x in traits.values())
    catalog[stem] = traits
    rgb = Image.open(images / "rgb_crop" / filename).convert("RGB")
    depth = Image.open(images / "depth_crop" / filename)
    # Per-image contrast for display only; not a metric depth scale.
    depth.thumbnail((720, 720), Image.Resampling.NEAREST)
    valid = sorted(x for x in depth.getdata() if x > 0)
    lo, hi = valid[len(valid)//50], valid[-len(valid)//50]
    gray = Image.new("L", depth.size)
    gray.putdata([max(0,min(255,round(255*(x-lo)/max(1,hi-lo)))) if x else 0 for x in depth.getdata()])
    rgb.thumbnail((720,720))
    rgb.save(out / (stem + "-rgb.webp"), quality=82)
    ImageOps.colorize(gray, "#142c35", "#e3efd4").save(out / (stem + "-depth.webp"), quality=82)
    cases.append(dict(id=stem, prediction=prediction, reference=reference))
metrics = []
for label, pattern in [("株高","株高: "),("鲜重","鲜重: "),("叶面积","叶面积: "),("总红果数","性能: ")]:
    values = re.findall(re.escape(pattern) + r"MAE=[\d.]+, RMSE=[\d.]+, R²=([-\d.]+)", log)
    metrics.append(dict(label=label, r2=float(values[-1])))
(out / "archive.json").write_text(json.dumps(dict(n=len(rows), cases=cases, metrics=metrics), ensure_ascii=False, indent=2), encoding="utf-8")
(Path(__file__).resolve().parents[1] / "backend/internal/httpapi/phenotype-data.json").write_text(json.dumps(catalog), encoding="utf-8")
