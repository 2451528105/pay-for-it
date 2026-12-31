# -*- coding: utf-8 -*-
"""
从仓库公共 data/*.xlsx 生成服务端成长卡 JSON。

表头需包含：
  code, title, value_kind, point, health, mind, skill, cognition, social, tip

用法：
  py server/data/xlsx_to_growth_cards.py
  py server/data/xlsx_to_growth_cards.py --all
"""

from __future__ import annotations

import argparse
import json
import re
from pathlib import Path

from openpyxl import load_workbook

REPO_ROOT = Path(__file__).resolve().parents[2]
DEFAULT_XLSX_DIR = REPO_ROOT / "data"
DEFAULT_OUT_DIR = Path(__file__).resolve().parent

LEVEL_BY_SUFFIX = {
	"low": "LOW",
	"medium": "MEDIUM",
	"high": "HIGH",
}

# 与客户端 GemKindUtil.Kind 顺序一致
VALUE_KIND_BY_NAME = {
	"HEALTH": 0,
	"MIND": 1,
	"SKILL": 2,
	"COGNITION": 3,
	"SOCIAL": 4,
}


def _as_str(v, default: str = "") -> str:
	if v is None:
		return default
	return str(v).strip()


def _as_int(v, default: int = 0) -> int:
	if v is None or v == "":
		return default
	return int(v)


def _infer_level_from_name(xlsx_path: Path) -> str | None:
	name = xlsx_path.stem.lower()
	for key, level in LEVEL_BY_SUFFIX.items():
		if name.endswith("_" + key) or name.endswith(key):
			return level
	return None


def convert_xlsx(xlsx_path: Path, out_path: Path, level: str) -> int:
	if not xlsx_path.is_file():
		raise FileNotFoundError(f"找不到表: {xlsx_path}")

	wb = load_workbook(xlsx_path, read_only=True, data_only=True)
	ws = wb.active
	rows = list(ws.iter_rows(values_only=True))
	if not rows:
		raise ValueError(f"空表: {xlsx_path}")

	headers = [_as_str(h) for h in rows[0]]
	required = [
		"code",
		"title",
		"value_kind",
		"point",
		"health",
		"mind",
		"skill",
		"cognition",
		"social",
		"tip",
	]
	missing = [c for c in required if c not in headers]
	if missing:
		raise ValueError(f"{xlsx_path.name} 缺少列: {missing}；实际表头={headers}")

	result: list[dict] = []
	seen: set[str] = set()
	for row in rows[1:]:
		if row is None or all(c is None or _as_str(c) == "" for c in row):
			continue

		d = dict(zip(headers, row))
		code = _as_str(d.get("code"))
		if not code:
			continue
		if code in seen:
			raise ValueError(f"重复 code: {code} ({xlsx_path.name})")
		seen.add(code)

		row_level = _as_str(d.get("level"), level) or level
		value_kind_name = _as_str(d.get("value_kind"))
		if value_kind_name not in VALUE_KIND_BY_NAME:
			raise ValueError(
				f"未知 value_kind: {value_kind_name} ({xlsx_path.name} / {code})"
			)

		result.append({
			"code": code,
			"title": _as_str(d.get("title")),
			"value_kind": VALUE_KIND_BY_NAME[value_kind_name],
			"point": _as_int(d.get("point"), 0),
			"level": row_level,
			"cost": {
				"HEALTH": _as_int(d.get("health"), 0),
				"MIND": _as_int(d.get("mind"), 0),
				"SKILL": _as_int(d.get("skill"), 0),
				"COGNITION": _as_int(d.get("cognition"), 0),
				"SOCIAL": _as_int(d.get("social"), 0),
			},
		})

	out_path.parent.mkdir(parents=True, exist_ok=True)
	out_path.write_text(
		json.dumps(result, ensure_ascii=False, indent=2) + "\n",
		encoding="utf-8",
	)
	return len(result)


def convert_all(xlsx_dir: Path, out_dir: Path) -> None:
	pattern = re.compile(r"^growth_cards_(low|medium|high)\.xlsx$", re.I)
	found = False
	for xlsx in sorted(xlsx_dir.glob("growth_cards_*.xlsx")):
		m = pattern.match(xlsx.name)
		if not m:
			continue
		found = True
		level = LEVEL_BY_SUFFIX[m.group(1).lower()]
		out = out_dir / f"growth_cards_{m.group(1).lower()}.json"
		n = convert_xlsx(xlsx, out, level)
		print(f"OK: {n:3d} cards  {xlsx.name} -> {out}  [{level}]")
	if not found:
		raise FileNotFoundError(
			f"在 {xlsx_dir} 下未找到 growth_cards_low/medium/high.xlsx"
		)


def main() -> None:
	parser = argparse.ArgumentParser(description="公共成长卡 xlsx -> 服务端 json")
	parser.add_argument(
		"--xlsx-dir",
		type=Path,
		default=DEFAULT_XLSX_DIR,
		help="公共 xlsx 目录（默认：仓库 data/）",
	)
	parser.add_argument(
		"--out-dir",
		type=Path,
		default=DEFAULT_OUT_DIR,
		help="服务端 json 输出目录（默认：server/data）",
	)
	parser.add_argument(
		"--all",
		action="store_true",
		help="转换 low/medium/high 三张表",
	)
	parser.add_argument("--xlsx", type=Path, help="单表路径")
	parser.add_argument("--out", type=Path, help="输出 json 路径")
	parser.add_argument(
		"--level",
		choices=["LOW", "MEDIUM", "HIGH"],
		help="写入 JSON 的 level；不传则尝试从文件名推断",
	)
	args = parser.parse_args()

	if args.all or (args.xlsx is None and args.out is None):
		convert_all(args.xlsx_dir, args.out_dir)
		return

	xlsx = args.xlsx or (args.xlsx_dir / "growth_cards_low.xlsx")
	out = args.out or (args.out_dir / "growth_cards_low.json")
	level = args.level or _infer_level_from_name(xlsx) or "LOW"

	n = convert_xlsx(xlsx, out, level)
	print(f"OK: {n} cards -> {out} [{level}]")


if __name__ == "__main__":
	main()
